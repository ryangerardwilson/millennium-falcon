package main

import (
	"fmt"
	"html"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (s *server) health(w http.ResponseWriter, r *http.Request) {
	conns, err := s.db.DB()
	if err == nil {
		err = conns.PingContext(r.Context())
	}
	if err != nil {
		http.Error(w, "database", http.StatusServiceUnavailable)
		return
	}
	_, _ = w.Write([]byte("ok\n"))
}

func (s *server) favicon(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><rect width="32" height="32" rx="16" fill="#111"/><text x="16" y="21" text-anchor="middle" font-family="Georgia" font-size="13" fill="#faf8f4">R</text></svg>`))
}

func (s *server) static(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("CDN-Cache-Control", "no-store")
	switch r.PathValue("file") {
	case "site.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(siteCSS)
	case "site.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(siteJS)
	default:
		http.NotFound(w, r)
	}
}

func (s *server) media(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !mediaName.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("CDN-Cache-Control", "no-store")
	http.ServeFile(w, r, s.cfg.MediaDir+"/"+name)
}

func (s *server) mediaSrc(path string) string {
	path = strings.TrimSpace(path)
	name := strings.TrimPrefix(path, "/media/")
	if name == "" || name == path || !mediaName.MatchString(name) {
		return path
	}
	info, err := os.Stat(filepath.Join(s.cfg.MediaDir, name))
	if err != nil {
		return path
	}
	return path + "?v=" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
}

func (s *server) homePage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	var err error
	v.Popular, err = s.popularPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	v.Posts, err = s.recentPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	s.render(w, "page-home", v)
}

func (s *server) essayIndex(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	posts, err := s.publishedPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	v.Posts = posts
	v.Heading = "Essays"
	v.Title = "Essays — " + v.Home.FooterName
	s.render(w, "page-essays", v)
}

func (s *server) essay(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	post, err := s.loadPost(r.Context(), r.PathValue("slug"))
	if !publishedNow(post, err) {
		http.NotFound(w, r)
		return
	}
	v.Post = post
	v.Title = post.Title
	v.Description = excerpt(post.Body)
	s.render(w, "page-essay", v)
}

func publishedNow(post Post, err error) bool {
	return err == nil && post.PublishedAt != nil && !post.PublishedAt.After(time.Now())
}

func (s *server) resources(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	pages, err := s.guides(r.Context())
	if err != nil {
		http.Error(w, "could not load guides", http.StatusInternalServerError)
		return
	}
	v.Pages = pages
	v.Title = "Resources — " + v.Home.FooterName
	s.render(w, "page-resources", v)
}

func (s *server) guide(w http.ResponseWriter, r *http.Request) {
	s.renderGuide(w, r, r.PathValue("slug"))
}

func (s *server) simplePage(w http.ResponseWriter, r *http.Request) {
	s.renderGuide(w, r, strings.TrimPrefix(r.URL.Path, "/"))
}

func (s *server) renderGuide(w http.ResponseWriter, r *http.Request, slug string) {
	if slug == "home" || checkSlug(slug) != nil {
		http.NotFound(w, r)
		return
	}
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	page, err := s.loadPage(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	v.Page = page
	v.Title = page.Title
	if slug == "about" {
		v.Title = "About — " + v.Home.FooterName
	}
	s.render(w, "page-page", v)
}

func (s *server) searchPage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	v.Query = strings.TrimSpace(r.URL.Query().Get("q"))
	v.Title = "Search"
	if v.Query != "" {
		posts, err := s.searchPosts(r.Context(), v.Query)
		if err != nil {
			http.Error(w, "could not search", http.StatusInternalServerError)
			return
		}
		v.Posts = posts
	}
	s.render(w, "page-search", v)
}

func (s *server) searchJSON(w http.ResponseWriter, r *http.Request) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	type hit struct {
		Slug  string `json:"slug"`
		Title string `json:"title"`
	}
	if query == "" {
		writeJSON(w, http.StatusOK, []hit{})
		return
	}
	posts, err := s.searchPosts(r.Context(), query)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "could not search"})
		return
	}
	out := make([]hit, 0, len(posts))
	for _, post := range posts {
		if len(out) == 8 {
			break
		}
		out = append(out, hit{Slug: post.Slug, Title: post.Title})
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *server) subscribe(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read the form", http.StatusBadRequest)
		return
	}
	next := safeNext(r.FormValue("next"))
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if checkEmail(email) != nil {
		http.Redirect(w, r, next+"?joined=0", http.StatusSeeOther)
		return
	}
	added, err := s.addSubscriber(r.Context(), email)
	if err != nil {
		http.Redirect(w, r, next+"?joined=0", http.StatusSeeOther)
		return
	}
	if added {
		if err := s.sendWelcome(r.Context(), email); err != nil {
			_ = s.dropSubscriber(r.Context(), email)
			http.Redirect(w, r, next+"?joined=0", http.StatusSeeOther)
			return
		}
	}
	http.Redirect(w, r, next+"?joined=1", http.StatusSeeOther)
}

func safeNext(raw string) string {
	switch raw {
	case "/", "/about", "/essays", "/resources":
		return raw
	default:
		return "/"
	}
}

func (s *server) unsubscribePage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.public(w, r)
	if !ok {
		return
	}
	v.Title = "Unsubscribe"
	if r.URL.Query().Get("done") == "1" {
		v.Notice = "If that address was on the list, it is off now."
	}
	if email := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("email"))); checkEmail(email) == nil {
		v.Query = email
	}
	s.render(w, "page-unsubscribe", v)
}

func (s *server) unsubscribe(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read the form", http.StatusBadRequest)
		return
	}
	email := strings.ToLower(strings.TrimSpace(r.FormValue("email")))
	if checkEmail(email) == nil {
		_ = s.dropSubscriber(r.Context(), email)
	}
	http.Redirect(w, r, "/unsubscribe?done=1", http.StatusSeeOther)
}

func (s *server) rss(w http.ResponseWriter, r *http.Request) {
	home, err := s.loadHome(r.Context())
	if err != nil {
		http.Error(w, "the site record is missing", http.StatusInternalServerError)
		return
	}
	posts, err := s.publishedPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	fmt.Fprintf(w, "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n<rss version=\"2.0\"><channel><title>%s</title><link>%s</link><description>%s</description>",
		html.EscapeString(home.MetaTitle), html.EscapeString(s.cfg.Origin), html.EscapeString(home.MetaDescription))
	for _, post := range posts {
		when := ""
		if post.PublishedAt != nil {
			when = post.PublishedAt.UTC().Format(time.RFC1123Z)
		}
		fmt.Fprintf(w, "<item><title>%s</title><link>%s</link><pubDate>%s</pubDate><description>%s</description></item>",
			html.EscapeString(post.Title), html.EscapeString(s.cfg.Origin+"/essays/"+post.Slug), html.EscapeString(when), html.EscapeString(excerpt(post.Body)))
	}
	fmt.Fprint(w, "</channel></rss>")
}
