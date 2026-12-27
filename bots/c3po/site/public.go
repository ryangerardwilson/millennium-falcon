package main

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"os"
	"path/filepath"
	"sort"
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
	_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" shape-rendering="crispEdges"><rect width="32" height="32" fill="#080808"/><rect x="4" y="4" width="24" height="24" fill="none" stroke="#ffffff" stroke-width="2"/><rect x="10" y="10" width="12" height="12" fill="none" stroke="#999999" stroke-width="2"/><rect x="14" y="14" width="4" height="4" fill="#ffffff"/></svg>`))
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
	http.ServeFile(w, r, filepath.Join(s.cfg.MediaDir, name))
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

func (s *server) baseView(w http.ResponseWriter, r *http.Request, nav string) (viewData, bool) {
	home, err := s.loadHome(r.Context())
	if err != nil {
		http.Error(w, "could not load holonet state", http.StatusInternalServerError)
		return viewData{}, false
	}
	return viewData{
		Home:        home,
		Title:       home.MetaTitle,
		Description: home.MetaDescription,
		Path:        r.URL.Path,
		Nav:         nav,
	}, true
}

func (s *server) homePage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "home")
	if !ok {
		return
	}
	releases, err := s.listReleases(r.Context(), true, 7)
	if err != nil {
		http.Error(w, "could not load transmissions", http.StatusInternalServerError)
		return
	}
	if len(releases) > 0 {
		feat := releases[0]
		v.Featured = &feat
		v.Releases = releases[1:]
	}
	s.render(w, "page-home", v)
}

func (s *server) logsIndex(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "logs")
	if !ok {
		return
	}
	releases, err := s.listReleases(r.Context(), true, 0)
	if err != nil {
		http.Error(w, "could not load transmissions", http.StatusInternalServerError)
		return
	}
	v.Releases = releases
	v.AllTags = collectTags(releases)
	v.Title = "Ship's Log — " + v.Home.FooterName
	s.render(w, "page-logs", v)
}

func (s *server) logDetail(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "logs")
	if !ok {
		return
	}
	slug := r.PathValue("slug")
	rel, err := s.loadRelease(r.Context(), slug)
	if err != nil || rel.Status != statusPublished {
		http.NotFound(w, r)
		return
	}
	all, _ := s.listReleases(r.Context(), true, 0)
	for i, item := range all {
		if item.Slug == rel.Slug {
			if i > 0 {
				newer := all[i-1]
				v.Next = &newer
			}
			if i+1 < len(all) {
				older := all[i+1]
				v.Prev = &older
			}
			break
		}
	}
	v.Release = &rel
	v.Title = rel.Title + " — " + v.Home.FooterName
	if rel.Subtitle != "" {
		v.Description = rel.Subtitle
	} else {
		v.Description = excerpt(rel.Body)
	}
	s.render(w, "page-log", v)
}

func (s *server) aboutPage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "about")
	if !ok {
		return
	}
	page, err := s.loadPage(r.Context(), "about")
	if err != nil {
		page = seedPages()[0]
	}
	v.Page = &page
	v.Title = page.Title + " — " + v.Home.FooterName
	s.render(w, "page-about", v)
}

func collectTags(releases []Release) []string {
	set := map[string]bool{}
	for _, r := range releases {
		for _, t := range r.Tags {
			set[t] = true
		}
	}
	out := make([]string, 0, len(set))
	for t := range set {
		out = append(out, t)
	}
	sort.Strings(out)
	return out
}

type searchEntry struct {
	Slug     string   `json:"slug"`
	Stardate string   `json:"stardate"`
	DateKey  string   `json:"date_key"`
	Title    string   `json:"title"`
	Subtitle string   `json:"subtitle"`
	Excerpt  string   `json:"excerpt"`
	Tags     []string `json:"tags"`
	Repos    []string `json:"repos"`
	Minutes  int      `json:"minutes"`
}

func (s *server) searchJSON(w http.ResponseWriter, r *http.Request) {
	releases, err := s.listReleases(r.Context(), true, 0)
	if err != nil {
		http.Error(w, "search unavailable", http.StatusInternalServerError)
		return
	}
	out := make([]searchEntry, 0, len(releases))
	for _, rel := range releases {
		out = append(out, searchEntry{
			Slug:     rel.Slug,
			Stardate: rel.Stardate,
			DateKey:  rel.DateKey,
			Title:    rel.Title,
			Subtitle: rel.Subtitle,
			Excerpt:  excerpt(rel.Body),
			Tags:     rel.Tags,
			Repos:    rel.Repos,
			Minutes:  rel.Minutes,
		})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

type rssDoc struct {
	XMLName xml.Name   `xml:"rss"`
	Version string     `xml:"version,attr"`
	Channel rssChannel `xml:"channel"`
}

type rssChannel struct {
	Title       string    `xml:"title"`
	Link        string    `xml:"link"`
	Description string    `xml:"description"`
	Items       []rssItem `xml:"item"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	GUID        string `xml:"guid"`
	PubDate     string `xml:"pubDate"`
	Description string `xml:"description"`
}

func (s *server) rss(w http.ResponseWriter, r *http.Request) {
	home, err := s.loadHome(r.Context())
	if err != nil {
		http.Error(w, "feed unavailable", http.StatusInternalServerError)
		return
	}
	releases, err := s.listReleases(r.Context(), true, 30)
	if err != nil {
		http.Error(w, "feed unavailable", http.StatusInternalServerError)
		return
	}
	items := make([]rssItem, 0, len(releases))
	for _, rel := range releases {
		pub := rel.CreatedAt
		if rel.PublishedAt != nil {
			pub = *rel.PublishedAt
		}
		desc := rel.Subtitle
		if desc == "" {
			desc = excerpt(rel.Body)
		}
		link := s.cfg.Origin + "/logs/" + rel.Slug
		items = append(items, rssItem{
			Title:       rel.Title,
			Link:        link,
			GUID:        link,
			PubDate:     pub.UTC().Format(time.RFC1123Z),
			Description: desc,
		})
	}
	doc := rssDoc{
		Version: "2.0",
		Channel: rssChannel{
			Title:       home.FooterName + " — Ship's Log",
			Link:        s.cfg.Origin + "/logs",
			Description: home.MetaDescription,
			Items:       items,
		},
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(doc)
}
