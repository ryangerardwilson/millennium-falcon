package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

// queueAnswer is what an essay write answers. The essay it wrote stays at the top level, where the answer had
// it before, so an older client still reads it; a delete has none. posts, schedule, and renamed are the queue
// the write left, read in its transaction, so a client replaces its list from this one answer instead of
// reading the essays and the schedule again. renamed is there because a future essay's slug carries its date:
// a move renames essays, and a client holding an old slug follows it to the new one.
type queueAnswer struct {
	*Post
	Posts    []Post       `json:"posts"`
	Schedule scheduleBody `json:"schedule"`
	Renamed  []renameBody `json:"renamed"`
}

type renameBody struct {
	From string `json:"from"`
	To   string `json:"to"`
}

func answerQueue(post *Post, view queueView) queueAnswer {
	posts := view.posts
	if posts == nil {
		posts = []Post{}
	}
	renamed := make([]renameBody, 0, len(view.renamed))
	for _, c := range view.renamed {
		renamed = append(renamed, renameBody{From: c.From, To: c.To})
	}
	return queueAnswer{Post: post, Posts: posts, Schedule: scheduleJSON(view.cad), Renamed: renamed}
}

// pageAnswer is what a page write answers: the page it saved at the top level, as before, and every page
// after the write. A delete has no page. pages is absent when the list could not be read; the write stands
// and a client reads the list again.
type pageAnswer struct {
	*Page
	Pages *[]Page `json:"pages,omitempty"`
}

func (s *server) answerPages(ctx context.Context, page *Page) pageAnswer {
	pages, err := s.listPages(ctx)
	if err != nil {
		return pageAnswer{Page: page}
	}
	if pages == nil {
		pages = []Page{}
	}
	return pageAnswer{Page: page, Pages: &pages}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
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
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load the landing page"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) apiPutLanding(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read the body"})
		return
	}
	var home Home
	if json.Unmarshal(raw, &home) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "landing page JSON is not valid"})
		return
	}
	home, err = normalizeHome(home)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.saveHome(r.Context(), home); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the landing page"})
		return
	}
	writeJSON(w, http.StatusOK, home)
}

func (s *server) apiListPosts(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var posts []Post
	var err error
	if r.URL.Query().Get("status") == "published" {
		posts, err = s.publishedPosts(r.Context())
	} else {
		posts, err = s.allPosts(r.Context())
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load essays"})
		return
	}
	if posts == nil {
		posts = []Post{}
	}
	writeJSON(w, http.StatusOK, posts)
}

// apiCreatePost queues a new essay. The server picks the slot, the slug, and the minutes.
func (s *server) apiCreatePost(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	title, body, err := readEssay(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	post, view, err := s.queueNew(r.Context(), title, body)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the essay"})
		return
	}
	writeJSON(w, http.StatusCreated, answerQueue(&post, view))
}

func (s *server) apiGetPost(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	post, err := s.loadPost(r.Context(), r.PathValue("slug"))
	if missing(err) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "essay not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load the essay"})
		return
	}
	writeJSON(w, http.StatusOK, post)
}

// apiPutPost changes the title and body. A future essay may get a new slug; a public one keeps its slug.
func (s *server) apiPutPost(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	title, body, err := readEssay(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	post, view, err := s.queueEdit(r.Context(), r.PathValue("slug"), title, body)
	if missing(err) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "essay not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the essay"})
		return
	}
	writeJSON(w, http.StatusOK, answerQueue(&post, view))
}

// apiDeletePost answers the queue the delete left. An essay already gone is not an error.
func (s *server) apiDeletePost(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	view, err := s.queueDelete(r.Context(), r.PathValue("slug"))
	if missing(err) {
		view, err = s.readQueue(r.Context())
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not delete the essay"})
		return
	}
	writeJSON(w, http.StatusOK, answerQueue(nil, view))
}

// readEssay reads title and body. Any other field, such as a slug or a date, is ignored.
func readEssay(r *http.Request) (string, string, error) {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return "", "", errors.New("could not read the body")
	}
	var in struct {
		Title string `json:"title"`
		Body  string `json:"body"`
	}
	if json.Unmarshal(raw, &in) != nil {
		return "", "", errors.New("essay JSON is not valid")
	}
	return checkEssayText(in.Title, in.Body)
}

func (s *server) apiListPages(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	pages, err := s.listPages(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load pages"})
		return
	}
	if pages == nil {
		pages = []Page{}
	}
	writeJSON(w, http.StatusOK, pages)
}

func (s *server) apiGetPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if slug == "home" {
		s.apiGetLanding(w, r)
		return
	}
	page, err := s.loadPage(r.Context(), slug)
	if missing(err) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "page not found"})
		return
	}
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not load the page"})
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *server) apiPutPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "could not read the body"})
		return
	}
	var page Page
	if json.Unmarshal(raw, &page) != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "page JSON is not valid"})
		return
	}
	slug := r.PathValue("slug")
	if page.Slug != "" && page.Slug != slug {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "slug does not match the URL"})
		return
	}
	page.Slug = slug
	page, err = normalizePage(page)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if err := s.savePage(r.Context(), page); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not save the page"})
		return
	}
	writeJSON(w, http.StatusOK, s.answerPages(r.Context(), &page))
}

func (s *server) apiDeletePage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	slug := r.PathValue("slug")
	if !isGuide(slug) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "that page stays"})
		return
	}
	if err := s.deletePage(r.Context(), slug); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not delete the page"})
		return
	}
	writeJSON(w, http.StatusOK, s.answerPages(r.Context(), nil))
}
