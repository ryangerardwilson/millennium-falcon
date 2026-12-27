package main

import (
	"bytes"
	"html/template"
	"net/http"
	"strings"
	"time"
)

type viewData struct {
	Home        Home
	Title       string
	Description string
	Path        string
	Nav         string
	Featured    *Release
	Releases    []Release
	Release     *Release
	Prev        *Release
	Next        *Release
	Page        *Page
	AllTags     []string
}

func parseTemplatesMedia(mediaSrc func(string) string) (*template.Template, error) {
	funcs := template.FuncMap{
		"md":       markdown,
		"asset":    assetPath,
		"mediaSrc": mediaSrc,
		"excerpt":  excerpt,
		"join":     strings.Join,
		"formatDay": func(t *time.Time, fallback string) string {
			if t != nil {
				return t.UTC().Format("Jan 2, 2006")
			}
			if parsed, err := time.Parse("2006-01-02", fallback); err == nil {
				return parsed.Format("Jan 2, 2006")
			}
			return fallback
		},
		"isoDate": func(t *time.Time, fallback string) string {
			if t != nil {
				return t.UTC().Format(time.RFC3339)
			}
			return fallback
		},
	}
	return template.New("site").Funcs(funcs).Parse(templatesHTML)
}

func (s *server) render(w http.ResponseWriter, name string, data viewData) {
	var buf bytes.Buffer
	if err := s.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
}
