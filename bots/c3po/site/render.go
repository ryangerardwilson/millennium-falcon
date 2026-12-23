package main

import (
	"html/template"
	"log"
	"net/http"
	"strings"
	"time"
)

type View struct {
	Title       string
	Description string
	Origin      string
	Path        string
	Year        int
	Home        Home
	Posts       []Post
	Popular     []Post
	Post        Post
	Page        Page
	Pages       []Page
	Heading     string
	Query       string
	Notice      string
	Joined      bool
	Saved       bool
	Error       string
	Email       string
	CSRF        string
	QuoteSlots  []Quote
	SocialSlots []Social
	Keys        []KeyRow
	NewKey      string
	SubCount    int
	CanDelete   bool
	Creating    bool
	Queue       []QueueRow
	Out         []QueueRow
	Schedule    ScheduleView
	Sheet       string
	When        string
}

func parseTemplates() (*template.Template, error) {
	return parseTemplatesMedia(nil)
}

func parseTemplatesMedia(media func(string) string) (*template.Template, error) {
	if media == nil {
		media = func(path string) string { return path }
	}
	return template.New("site").Funcs(template.FuncMap{
		"em":    emphasis,
		"date":  dateText,
		"ymd":   ymd,
		"md":    markdown,
		"media": media,
		"asset": assetPath,
		"under": under,
	}).Parse(templatesHTML)
}

// under reports whether path is prefix or a path below it.
func under(path, prefix string) bool {
	return path == prefix || strings.HasPrefix(path, prefix+"/")
}

func dateText(v any) string {
	switch t := v.(type) {
	case time.Time:
		if t.IsZero() {
			return ""
		}
		return t.In(displayZone()).Format("January 2, 2006")
	case *time.Time:
		if t == nil || t.IsZero() {
			return ""
		}
		return t.In(displayZone()).Format("January 2, 2006")
	default:
		return ""
	}
}

func ymd(t *time.Time) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02")
}

func (s *server) render(w http.ResponseWriter, name string, v View) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.tpl.ExecuteTemplate(w, name, v); err != nil {
		log.Printf("render %s: %v", name, err)
	}
}

func (s *server) base(r *http.Request) (View, error) {
	home, err := s.loadHome(r.Context())
	if err != nil {
		return View{}, err
	}
	return View{
		Home:        home,
		Origin:      s.cfg.Origin,
		Path:        r.URL.Path,
		Year:        time.Now().Year(),
		Title:       home.MetaTitle,
		Description: home.MetaDescription,
	}, nil
}

func (s *server) public(w http.ResponseWriter, r *http.Request) (View, bool) {
	v, err := s.base(r)
	if err != nil {
		http.Error(w, "the site record is missing", http.StatusInternalServerError)
		return View{}, false
	}
	switch r.URL.Query().Get("joined") {
	case "1":
		v.Notice = "You are in."
	case "0":
		v.Error = "That email did not work."
	}
	return v, true
}
