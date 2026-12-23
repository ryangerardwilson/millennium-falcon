package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type scheduleBody struct {
	Weekday int    `json:"weekday"`
	Time    string `json:"time"`
	Zone    string `json:"zone"`
}

type keyBody struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Prefix  string `json:"prefix"`
	Created string `json:"created_at"`
	Token   string `json:"token,omitempty"`
}

// scheduleAnswer is the weekly slot at the top level, as before, and the queue the slot laid out, with the
// essays that moved renamed, so a client replaces the schedule and the queue from this one answer.
type scheduleAnswer struct {
	scheduleBody
	Posts   []Post       `json:"posts"`
	Renamed []renameBody `json:"renamed"`
}

// keyAnswer is what a key write answers: the new key, with its token shown this once, at the top level as
// before, and every key after the write. A revoke has no key. keys is absent when the list could not be read;
// the write stands and a client reads the list again.
type keyAnswer struct {
	*keyBody
	Keys *[]keyBody `json:"keys,omitempty"`
}

func (s *server) answerKeys(ctx context.Context, key *keyBody) keyAnswer {
	rows, err := s.listKeys(ctx)
	if err != nil {
		return keyAnswer{keyBody: key}
	}
	keys := make([]keyBody, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, keyJSON(row, ""))
	}
	return keyAnswer{keyBody: key, Keys: &keys}
}

func (s *server) apiGetSchedule(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	cad, err := s.loadCadence(r.Context(), s.db)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load the schedule"})
		return
	}
	writeJSON(w, http.StatusOK, scheduleJSON(cad))
}

func (s *server) apiPutSchedule(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in scheduleBody
	if !readJSON(w, r, &in) {
		return
	}
	cad, err := parseCadence(strconv.Itoa(in.Weekday), in.Time, in.Zone)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	view, err := s.saveCadence(r.Context(), cad)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the schedule"})
		return
	}
	queue := answerQueue(nil, view)
	writeJSON(w, http.StatusOK, scheduleAnswer{scheduleBody: queue.Schedule, Posts: queue.Posts, Renamed: queue.Renamed})
}

func scheduleJSON(cad cadence) scheduleBody {
	zone := ""
	if cad.Zone != nil {
		zone = cad.Zone.String()
	}
	return scheduleBody{Weekday: int(cad.Weekday), Time: cad.clock(), Zone: zone}
}

func (s *server) apiPostUp(w http.ResponseWriter, r *http.Request) {
	s.apiShiftPost(w, r, -1)
}

func (s *server) apiPostDown(w http.ResponseWriter, r *http.Request) {
	s.apiShiftPost(w, r, 1)
}

func (s *server) apiShiftPost(w http.ResponseWriter, r *http.Request, dir int) {
	if !s.authorize(w, r) {
		return
	}
	slug := r.PathValue("slug")
	view, err := s.queueSwap(r.Context(), slug, dir)
	if writeQueueErr(w, err) {
		return
	}
	post, ok := view.find(view.follow(slug))
	if !ok {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "essay not found"})
		return
	}
	writeJSON(w, http.StatusOK, answerQueue(&post, view))
}

func writeQueueErr(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if missing(err) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "essay not found"})
		return true
	}
	if errors.Is(err, errNoMove) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return true
	}
	if errors.Is(err, errQueueMoved) {
		writeJSON(w, http.StatusConflict, map[string]string{"error": "the queue changed while saving, try again"})
		return true
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not move the essay"})
	return true
}

func (s *server) apiPutMedia(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	field := r.PathValue("name")
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxPhotoBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read the photo"})
		return
	}
	path, err := s.writePhoto(field, raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	home, err := s.loadHome(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load the landing page"})
		return
	}
	if field == "portrait" {
		home.Portrait = path
	} else {
		home.Cover = path
	}
	if err := s.saveHome(r.Context(), home); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the landing page"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) writePhoto(field string, raw []byte) (string, error) {
	if field != "portrait" && field != "cover" {
		return "", errors.New("photo must be portrait or cover")
	}
	if len(raw) == 0 || len(raw) > maxPhotoBytes {
		return "", errors.New("photo is empty or too large")
	}
	jpegBytes, err := preparePhoto(raw)
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(s.cfg.MediaDir, 0o700); err != nil {
		return "", err
	}
	for _, ext := range []string{".png", ".webp", ".heic"} {
		_ = os.Remove(filepath.Join(s.cfg.MediaDir, field+ext))
	}
	name := field + ".jpg"
	if err := os.WriteFile(filepath.Join(s.cfg.MediaDir, name), jpegBytes, 0o600); err != nil {
		return "", err
	}
	return "/media/" + name, nil
}

func (s *server) apiListKeys(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	rows, err := s.listKeys(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load keys"})
		return
	}
	out := make([]keyBody, 0, len(rows))
	for _, row := range rows {
		out = append(out, keyJSON(row, ""))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) apiCreateKey(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !readJSON(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if err := requireLen("name", name, 40); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	token, err := newAPIKey()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not create a key"})
		return
	}
	prefix := token
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	id, err := s.insertKey(r.Context(), name, prefix, hashKey(token))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not create a key"})
		return
	}
	key := keyBody{ID: id, Name: name, Prefix: prefix, Created: time.Now().UTC().Format(time.RFC3339), Token: token}
	writeJSON(w, http.StatusCreated, s.answerKeys(r.Context(), &key))
}

func (s *server) apiDeleteKey(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "key not found"})
		return
	}
	if err := s.deleteKey(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not revoke the key"})
		return
	}
	writeJSON(w, http.StatusOK, s.answerKeys(r.Context(), nil))
}

func keyJSON(row KeyRow, token string) keyBody {
	return keyBody{ID: row.ID, Name: row.Name, Prefix: row.Prefix, Created: row.Created.UTC().Format(time.RFC3339), Token: token}
}

func readJSON(w http.ResponseWriter, r *http.Request, dest any) bool {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil || json.Unmarshal(raw, dest) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "JSON is not valid"})
		return false
	}
	return true
}
