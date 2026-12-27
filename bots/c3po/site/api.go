package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"gorm.io/gorm"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read request body"})
		return false
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON body"})
		return false
	}
	return true
}

func hashKey(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func newAPIKey() (string, error) {
	token, err := randomToken()
	if err != nil {
		return "", err
	}
	return "rgw_" + token, nil
}

func (s *server) authorize(w http.ResponseWriter, r *http.Request) bool {
	header := r.Header.Get("Authorization")
	token, ok := strings.CutPrefix(header, "Bearer ")
	token = strings.TrimSpace(token)
	if !ok || !strings.HasPrefix(token, "rgw_") || !s.keyOK(r.Context(), hashKey(token)) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "api key required"})
		return false
	}
	return true
}

func (s *server) apiGetLanding(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	home, err := s.loadHome(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load landing"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) apiPutLanding(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in Home
	if !readJSON(w, r, &in) {
		return
	}
	home, err := normalizeHome(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.saveHome(r.Context(), home); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save landing"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) apiPutMedia(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	field := r.PathValue("name")
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxPhotoBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read photo"})
		return
	}
	path, err := s.writePhoto(field, raw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	home, err := s.loadHome(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load landing"})
		return
	}
	if field == "portrait" {
		home.Portrait = path
	} else {
		home.Cover = path
	}
	if err := s.saveHome(r.Context(), home); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save landing"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) apiListReleases(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	onlyPublished := r.URL.Query().Get("status") == statusPublished
	releases, err := s.listReleases(r.Context(), onlyPublished, 0)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list releases"})
		return
	}
	writeJSON(w, http.StatusOK, releases)
}

func (s *server) apiCreateRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in Release
	if !readJSON(w, r, &in) {
		return
	}
	norm, err := normalizeRelease(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rel, created, err := s.createRelease(r.Context(), norm)
	if err != nil {
		writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		return
	}
	code := http.StatusCreated
	if !created {
		code = http.StatusOK
	}
	writeJSON(w, code, rel)
}

func (s *server) apiGetRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	rel, err := s.loadRelease(r.Context(), r.PathValue("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "release not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load release"})
		return
	}
	writeJSON(w, http.StatusOK, rel)
}

func (s *server) apiPutRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in Release
	if !readJSON(w, r, &in) {
		return
	}
	slug := r.PathValue("slug")
	if in.Slug == "" {
		in.Slug = slug
	}
	norm, err := normalizeRelease(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	rel, err := s.updateRelease(r.Context(), slug, norm)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "release not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, rel)
}

func (s *server) apiDeleteRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	err := s.deleteRelease(r.Context(), r.PathValue("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "release not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not delete release"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

func (s *server) apiListPages(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	pages, err := s.listPages(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list pages"})
		return
	}
	writeJSON(w, http.StatusOK, pages)
}

func (s *server) apiGetPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	page, err := s.loadPage(r.Context(), r.PathValue("slug"))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "page not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load page"})
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *server) apiPutPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in Page
	if !readJSON(w, r, &in) {
		return
	}
	in.Slug = r.PathValue("slug")
	norm, err := normalizePage(in)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.savePage(r.Context(), norm); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save page"})
		return
	}
	writeJSON(w, http.StatusOK, norm)
}

func (s *server) apiDeletePage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	if err := s.deletePage(r.Context(), r.PathValue("slug")); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not delete page"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

type keyBody struct {
	ID      int64  `json:"id"`
	Name    string `json:"name"`
	Prefix  string `json:"prefix"`
	Created string `json:"created_at"`
	Token   string `json:"token,omitempty"`
}

func (s *server) apiListKeys(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	rows, err := s.listKeys(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not list keys"})
		return
	}
	out := make([]keyBody, 0, len(rows))
	for _, row := range rows {
		out = append(out, keyBody{ID: row.ID, Name: row.Name, Prefix: row.Prefix, Created: row.CreatedAt.UTC().Format("2006-01-02T15:04:05Z")})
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
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name is required"})
		return
	}
	tok, err := newAPIKey()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not generate key"})
		return
	}
	row, err := s.createKey(r.Context(), in.Name, tok[:12], hashKey(tok))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save key"})
		return
	}
	writeJSON(w, http.StatusCreated, keyBody{ID: row.ID, Name: row.Name, Prefix: row.Prefix, Created: row.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"), Token: tok})
}

func (s *server) apiDeleteKey(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid key id"})
		return
	}
	if err := s.deleteKey(r.Context(), id); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not delete key"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]bool{"deleted": true})
}
