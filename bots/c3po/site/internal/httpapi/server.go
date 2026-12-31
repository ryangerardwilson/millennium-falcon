// Package httpapi serves the public HTML/RSS/search routes and the OpenAPI
// /api/v1/* JSON admin API using only domain.Service and generated contract
// types (BD-5, BD-6, AP-1..AP-5, AP-10).
package httpapi

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"ryangerardwilson.com/site/internal/contract"
	"ryangerardwilson.com/site/internal/domain"
)

const (
	defaultAPILimit = 100
	maxAPILimit     = 500
	maxMediaBytes   = 12 << 20
)

var mediaNameRe = regexp.MustCompile(`^[a-z0-9-]+\.jpg$`)

// Assets supplies embedded static files and template source to the HTTP layer.
type Assets struct {
	SiteCSS       []byte
	SiteJS        []byte
	TemplatesHTML string
	AssetPath     func(name string) string
	Markdown      func(src string) template.HTML
}

// Config holds HTTP-layer configuration values.
type Config struct {
	Origin   string
	MediaDir string
}

// ViewData is passed to HTML templates.
type ViewData struct {
	Home        contract.Landing
	Title       string
	Description string
	Path        string
	Nav         string
	Featured    *contract.Release
	Releases    []contract.Release
	Release     *contract.Release
	Prev        *domain.ReleaseSummary
	Next        *domain.ReleaseSummary
	Page        *contract.Page
	AllTags     []string
}

// Server is the HTTP adapter over domain.Service.
type Server struct {
	svc    *domain.Service
	cfg    Config
	assets Assets
	tpl    *template.Template
}

// New constructs a Server and parses embedded HTML templates.
func New(svc *domain.Service, cfg Config, assets Assets) (*Server, error) {
	s := &Server{svc: svc, cfg: cfg, assets: assets}
	tpl, err := ParseTemplates(assets, s.mediaSrc)
	if err != nil {
		return nil, err
	}
	s.tpl = tpl
	return s, nil
}

// ParseTemplates builds the site html/template set with media cache-busting.
func ParseTemplates(assets Assets, mediaSrc func(string) string) (*template.Template, error) {
	funcs := template.FuncMap{
		"md":       assets.Markdown,
		"asset":    assets.AssetPath,
		"mediaSrc": mediaSrc,
		"excerpt":  domain.Excerpt,
		"join":     strings.Join,
		"toJSON": func(v any) template.JS {
			raw, err := json.Marshal(v)
			if err != nil {
				return template.JS("{}")
			}
			safe := strings.ReplaceAll(string(raw), "</", "<\\/")
			return template.JS(safe)
		},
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
	return template.New("site").Funcs(funcs).Parse(assets.TemplatesHTML)
}

// Routes registers all public and OpenAPI /api/v1/* endpoints.
func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /favicon.svg", s.favicon)
	mux.HandleFunc("GET /static/{file}", s.static)
	mux.HandleFunc("GET /media/{name}", s.media)
	mux.HandleFunc("GET /rss.xml", s.rss)
	mux.HandleFunc("GET /search.json", s.searchJSON)
	mux.HandleFunc("GET /about", s.aboutPage)
	mux.HandleFunc("GET /logs", s.logsIndex)
	mux.HandleFunc("GET /logs/{slug}", s.logDetail)
	mux.HandleFunc("GET /releases", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/logs", http.StatusMovedPermanently)
	})
	mux.HandleFunc("GET /releases/{slug}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/logs/"+r.PathValue("slug"), http.StatusMovedPermanently)
	})

	// Admin JSON API (Bearer rgw_... auth, OpenAPI contract validated)
	mux.HandleFunc("GET /api/v1/landing", s.apiGetLanding)
	mux.HandleFunc("PUT /api/v1/landing", s.apiPutLanding)
	mux.HandleFunc("PUT /api/v1/media/{name}", s.apiPutMedia)
	mux.HandleFunc("GET /api/v1/releases", s.apiListReleases)
	mux.HandleFunc("POST /api/v1/releases", s.apiCreateRelease)
	mux.HandleFunc("GET /api/v1/releases/{slug}", s.apiGetRelease)
	mux.HandleFunc("PUT /api/v1/releases/{slug}", s.apiPutRelease)
	mux.HandleFunc("DELETE /api/v1/releases/{slug}", s.apiDeleteRelease)
	mux.HandleFunc("GET /api/v1/pages", s.apiListPages)
	mux.HandleFunc("GET /api/v1/pages/{slug}", s.apiGetPage)
	mux.HandleFunc("PUT /api/v1/pages/{slug}", s.apiPutPage)
	mux.HandleFunc("DELETE /api/v1/pages/{slug}", s.apiDeletePage)
	mux.HandleFunc("GET /api/v1/keys", s.apiListKeys)
	mux.HandleFunc("POST /api/v1/keys", s.apiCreateKey)
	mux.HandleFunc("DELETE /api/v1/keys/{id}", s.apiDeleteKey)

	mux.HandleFunc("GET /{$}", s.homePage)
	return mux
}

func (s *Server) authorize(w http.ResponseWriter, r *http.Request) bool {
	token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || !s.svc.AuthorizeToken(r.Context(), token) {
		contract.WriteError(w, http.StatusUnauthorized, "api key required")
		return false
	}
	return true
}

func writeDomainError(w http.ResponseWriter, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		contract.WriteError(w, http.StatusBadRequest, strings.TrimPrefix(err.Error(), domain.ErrValidation.Error()+": "))
	case errors.Is(err, domain.ErrNotFound):
		contract.WriteError(w, http.StatusNotFound, fallbackMsg)
	case errors.Is(err, domain.ErrConflict):
		contract.WriteError(w, http.StatusConflict, "resource already exists")
	default:
		contract.WriteError(w, http.StatusInternalServerError, fallbackMsg)
	}
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.Ping(r.Context()); err != nil {
		contract.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
		return
	}
	contract.WriteJSON(w, http.StatusOK, contract.HealthStatus{Status: "ok"})
}

func (s *Server) favicon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/svg+xml")
	_, _ = w.Write([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" shape-rendering="crispEdges"><rect width="32" height="32" fill="#080808"/><rect x="4" y="4" width="24" height="24" fill="none" stroke="#ffffff" stroke-width="2"/><rect x="10" y="10" width="12" height="12" fill="none" stroke="#999999" stroke-width="2"/><rect x="14" y="14" width="4" height="4" fill="#ffffff"/></svg>`))
}

func (s *Server) static(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("CDN-Cache-Control", "no-store")
	switch r.PathValue("file") {
	case "site.css":
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
		_, _ = w.Write(s.assets.SiteCSS)
	case "site.js":
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(s.assets.SiteJS)
	default:
		http.NotFound(w, r)
	}
}

func (s *Server) media(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if !mediaNameRe.MatchString(name) {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=0, must-revalidate")
	w.Header().Set("CDN-Cache-Control", "no-store")
	http.ServeFile(w, r, filepath.Join(s.cfg.MediaDir, name))
}

func (s *Server) mediaSrc(path string) string {
	path = strings.TrimSpace(path)
	name := strings.TrimPrefix(path, "/media/")
	if name == "" || name == path || !mediaNameRe.MatchString(name) {
		return path
	}
	info, err := os.Stat(filepath.Join(s.cfg.MediaDir, name))
	if err != nil {
		return path
	}
	return path + "?v=" + strconv.FormatInt(info.ModTime().UnixNano(), 10)
}

func (s *Server) searchJSON(w http.ResponseWriter, r *http.Request) {
	releases, err := s.svc.ListReleases(r.Context(), "", true, defaultAPILimit, 0)
	if err != nil {
		contract.WriteError(w, http.StatusInternalServerError, "search unavailable")
		return
	}
	out := make([]contract.SearchEntry, 0, len(releases))
	for _, rel := range releases {
		out = append(out, contract.SearchEntry{
			Slug:     rel.Slug,
			Stardate: rel.Stardate,
			DateKey:  rel.DateKey,
			Title:    rel.Title,
			Subtitle: rel.Subtitle,
			Excerpt:  domain.Excerpt(rel.Body),
			Tags:     nonNilStrings(rel.Tags),
			Repos:    nonNilStrings(rel.Repos),
			Minutes:  rel.Minutes,
		})
	}
	contract.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) apiGetLanding(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	landing, err := s.svc.GetLanding(r.Context())
	if err != nil {
		contract.WriteError(w, http.StatusInternalServerError, "could not load landing")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractLanding(landing))
}

func (s *Server) apiPutLanding(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in contract.Landing
	if err := contract.DecodeStrictJSON(r, &in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := s.svc.SaveLanding(r.Context(), fromContractLanding(in))
	if err != nil {
		writeDomainError(w, err, "could not save landing")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractLanding(saved))
}

func (s *Server) apiPutMedia(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxMediaBytes+1))
	if err != nil {
		contract.WriteError(w, http.StatusBadRequest, "could not read photo")
		return
	}
	landing, err := s.svc.UploadMedia(r.Context(), r.PathValue("name"), raw)
	if err != nil {
		writeDomainError(w, err, "could not save landing")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractLanding(landing))
}

func (s *Server) apiListReleases(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	status, err := contract.ValidateReleaseStatusQuery(r.URL.Query().Get("status"))
	if err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	limit, offset, err := contract.ParsePagination(r, defaultAPILimit, maxAPILimit)
	if err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	onlyPublished := status == string(domain.StatusPublished)
	releases, err := s.svc.ListReleases(r.Context(), status, onlyPublished, limit, offset)
	if err != nil {
		writeDomainError(w, err, "could not list releases")
		return
	}
	out := make([]contract.Release, 0, len(releases))
	for _, rel := range releases {
		out = append(out, toContractRelease(rel))
	}
	contract.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) apiCreateRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in contract.Release
	if err := contract.DecodeStrictJSON(r, &in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := contract.ValidateReleaseInput(in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	rel, created, err := s.svc.CreateRelease(r.Context(), fromContractRelease(in))
	if err != nil {
		writeDomainError(w, err, "could not create release")
		return
	}
	code := http.StatusCreated
	if !created {
		code = http.StatusOK
	}
	contract.WriteJSON(w, code, toContractRelease(rel))
}

func (s *Server) apiGetRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	rel, err := s.svc.GetRelease(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeDomainError(w, err, "release not found")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractRelease(rel))
}

func (s *Server) apiPutRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in contract.Release
	if err := contract.DecodeStrictJSON(r, &in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := contract.ValidateReleaseInput(in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	rel, err := s.svc.UpdateRelease(r.Context(), r.PathValue("slug"), fromContractRelease(in))
	if err != nil {
		writeDomainError(w, err, "release not found")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractRelease(rel))
}

func (s *Server) apiDeleteRelease(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	if err := s.svc.DeleteRelease(r.Context(), r.PathValue("slug")); err != nil {
		writeDomainError(w, err, "release not found")
		return
	}
	contract.WriteNoContent(w)
}

func (s *Server) apiListPages(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	limit, offset, err := contract.ParsePagination(r, defaultAPILimit, 200)
	if err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	pages, err := s.svc.ListPages(r.Context(), limit, offset)
	if err != nil {
		contract.WriteError(w, http.StatusInternalServerError, "could not list pages")
		return
	}
	out := make([]contract.Page, 0, len(pages))
	for _, p := range pages {
		out = append(out, toContractPage(p))
	}
	contract.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) apiGetPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	page, err := s.svc.GetPage(r.Context(), r.PathValue("slug"))
	if err != nil {
		writeDomainError(w, err, "page not found")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractPage(page))
}

func (s *Server) apiPutPage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in contract.Page
	if err := contract.DecodeStrictJSON(r, &in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	slug := r.PathValue("slug")
	if err := contract.ValidatePageInput(slug, in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	saved, err := s.svc.SavePage(r.Context(), slug, domain.Page{Slug: slug, Title: in.Title, Body: in.Body})
	if err != nil {
		writeDomainError(w, err, "could not save page")
		return
	}
	contract.WriteJSON(w, http.StatusOK, toContractPage(saved))
}

func (s *Server) apiDeletePage(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	if err := s.svc.DeletePage(r.Context(), r.PathValue("slug")); err != nil {
		writeDomainError(w, err, "page not found")
		return
	}
	contract.WriteNoContent(w)
}

func (s *Server) apiListKeys(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	keys, err := s.svc.ListKeys(r.Context(), defaultAPILimit, 0)
	if err != nil {
		contract.WriteError(w, http.StatusInternalServerError, "could not list keys")
		return
	}
	out := make([]contract.Key, 0, len(keys))
	for _, k := range keys {
		out = append(out, toContractKey(k))
	}
	contract.WriteJSON(w, http.StatusOK, out)
}

func (s *Server) apiCreateKey(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	var in contract.CreateKeyRequest
	if err := contract.DecodeStrictJSON(r, &in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := contract.ValidateCreateKey(in); err != nil {
		contract.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	created, err := s.svc.CreateKey(r.Context(), in.Name)
	if err != nil {
		writeDomainError(w, err, "could not save key")
		return
	}
	contract.WriteJSON(w, http.StatusCreated, toContractKey(created))
}

func (s *Server) apiDeleteKey(w http.ResponseWriter, r *http.Request) {
	if !s.authorize(w, r) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		contract.WriteError(w, http.StatusBadRequest, "invalid key id")
		return
	}
	if err := s.svc.DeleteKey(r.Context(), id); err != nil {
		writeDomainError(w, err, "key not found")
		return
	}
	contract.WriteNoContent(w)
}

func (s *Server) baseView(w http.ResponseWriter, r *http.Request, nav string) (ViewData, bool) {
	landing, err := s.svc.GetLanding(r.Context())
	if err != nil {
		http.Error(w, "could not load site", http.StatusInternalServerError)
		return ViewData{}, false
	}
	cl := toContractLanding(landing)
	return ViewData{
		Home:        cl,
		Title:       cl.MetaTitle,
		Description: cl.MetaDescription,
		Path:        r.URL.Path,
		Nav:         nav,
	}, true
}

func (s *Server) homePage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "home")
	if !ok {
		return
	}
	releases, err := s.svc.ListReleases(r.Context(), "", true, 7, 0)
	if err != nil {
		http.Error(w, "could not load release notes", http.StatusInternalServerError)
		return
	}
	if len(releases) > 0 {
		feat := toContractRelease(releases[0])
		v.Featured = &feat
		for _, item := range releases[1:] {
			v.Releases = append(v.Releases, toContractRelease(item))
		}
	}
	s.render(w, "page-home", v)
}

func (s *Server) logsIndex(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "logs")
	if !ok {
		return
	}
	releases, err := s.svc.ListReleases(r.Context(), "", true, defaultAPILimit, 0)
	if err != nil {
		http.Error(w, "could not load release notes", http.StatusInternalServerError)
		return
	}
	for _, rel := range releases {
		v.Releases = append(v.Releases, toContractRelease(rel))
	}
	v.AllTags = collectTags(releases)
	v.Title = "Release Notes — " + v.Home.FooterName
	s.render(w, "page-logs", v)
}

func (s *Server) logDetail(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "logs")
	if !ok {
		return
	}
	rel, err := s.svc.GetRelease(r.Context(), r.PathValue("slug"))
	if err != nil || rel.Status != domain.StatusPublished {
		http.NotFound(w, r)
		return
	}
	prev, next, _ := s.svc.NeighborReleases(r.Context(), rel.Slug)
	cr := toContractRelease(rel)
	v.Release = &cr
	v.Prev = prev
	v.Next = next
	v.Title = rel.Title + " — " + v.Home.FooterName
	if rel.Subtitle != "" {
		v.Description = rel.Subtitle
	} else {
		v.Description = domain.Excerpt(rel.Body)
	}
	s.render(w, "page-log", v)
}

func (s *Server) aboutPage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.baseView(w, r, "about")
	if !ok {
		return
	}
	page, err := s.svc.GetPage(r.Context(), "about")
	if err != nil {
		page = domain.DefaultAboutPage()
	}
	cp := toContractPage(page)
	v.Page = &cp
	v.Title = page.Title + " — " + v.Home.FooterName
	s.render(w, "page-about", v)
}

func (s *Server) render(w http.ResponseWriter, name string, data ViewData) {
	var buf bytes.Buffer
	if err := s.tpl.ExecuteTemplate(&buf, name, data); err != nil {
		http.Error(w, "render error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(buf.Bytes())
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

func (s *Server) rss(w http.ResponseWriter, r *http.Request) {
	landing, err := s.svc.GetLanding(r.Context())
	if err != nil {
		http.Error(w, "feed unavailable", http.StatusInternalServerError)
		return
	}
	releases, err := s.svc.ListReleases(r.Context(), "", true, 30, 0)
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
			desc = domain.Excerpt(rel.Body)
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
			Title:       landing.FooterName + " — Ship's Log",
			Link:        s.cfg.Origin + "/logs",
			Description: landing.MetaDescription,
			Items:       items,
		},
	}
	w.Header().Set("Content-Type", "application/rss+xml; charset=utf-8")
	_, _ = w.Write([]byte(xml.Header))
	_ = xml.NewEncoder(w).Encode(doc)
}

func collectTags(releases []domain.Release) []string {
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

func nonNilStrings(in []string) []string {
	if in == nil {
		return []string{}
	}
	return in
}

// ToContractLanding converts a domain.Landing to the generated contract type.
func ToContractLanding(l domain.Landing) contract.Landing { return toContractLanding(l) }

// ToContractRelease converts a domain.Release to the generated contract type.
func ToContractRelease(r domain.Release) contract.Release { return toContractRelease(r) }

// ToContractPage converts a domain.Page to the generated contract type.
func ToContractPage(p domain.Page) contract.Page { return toContractPage(p) }

func toContractLanding(l domain.Landing) contract.Landing {
	socials := make([]contract.Social, 0, len(l.Socials))
	for _, s := range l.Socials {
		socials = append(socials, contract.Social{Label: s.Label, URL: s.URL})
	}
	crew := make([]contract.CrewMember, 0, len(l.Crew))
	for _, c := range l.Crew {
		crew = append(crew, contract.CrewMember{Code: c.Code, Role: c.Role, Summary: c.Summary})
	}
	return contract.Landing{
		AboutHeading:    l.AboutHeading,
		AboutText:       l.AboutText,
		Beacon:          l.Beacon,
		BrandFull:       l.BrandFull,
		BrandShort:      l.BrandShort,
		Cover:           l.Cover,
		Crew:            crew,
		FooterName:      l.FooterName,
		Hero:            l.Hero,
		Lede:            l.Lede,
		MetaDescription: l.MetaDescription,
		MetaTitle:       l.MetaTitle,
		Portrait:        l.Portrait,
		Socials:         socials,
	}
}

func fromContractLanding(l contract.Landing) domain.Landing {
	socials := make([]domain.Social, 0, len(l.Socials))
	for _, s := range l.Socials {
		socials = append(socials, domain.Social{Label: s.Label, URL: s.URL})
	}
	crew := make([]domain.CrewMember, 0, len(l.Crew))
	for _, c := range l.Crew {
		crew = append(crew, domain.CrewMember{Code: c.Code, Role: c.Role, Summary: c.Summary})
	}
	return domain.Landing{
		AboutHeading:    l.AboutHeading,
		AboutText:       l.AboutText,
		Beacon:          l.Beacon,
		BrandFull:       l.BrandFull,
		BrandShort:      l.BrandShort,
		Cover:           l.Cover,
		Crew:            crew,
		FooterName:      l.FooterName,
		Hero:            l.Hero,
		Lede:            l.Lede,
		MetaDescription: l.MetaDescription,
		MetaTitle:       l.MetaTitle,
		Portrait:        l.Portrait,
		Socials:         socials,
	}
}

func toContractRelease(r domain.Release) contract.Release {
	return contract.Release{
		ID:           r.ID,
		Slug:         r.Slug,
		DateKey:      r.DateKey,
		Stardate:     r.Stardate,
		Title:        r.Title,
		Subtitle:     r.Subtitle,
		Body:         r.Body,
		Tags:         nonNilStrings(r.Tags),
		Repos:        nonNilStrings(r.Repos),
		Minutes:      r.Minutes,
		Status:       string(r.Status),
		SourceDigest: r.SourceDigest,
		PublishedAt:  r.PublishedAt,
		CreatedAt:    r.CreatedAt,
		UpdatedAt:    r.UpdatedAt,
	}
}

func fromContractRelease(r contract.Release) domain.Release {
	return domain.Release{
		ID:           r.ID,
		Slug:         r.Slug,
		DateKey:      r.DateKey,
		Stardate:     r.Stardate,
		Title:        r.Title,
		Subtitle:     r.Subtitle,
		Body:         r.Body,
		Tags:         r.Tags,
		Repos:        r.Repos,
		Minutes:      r.Minutes,
		Status:       domain.ReleaseStatus(r.Status),
		SourceDigest: r.SourceDigest,
		PublishedAt:  r.PublishedAt,
	}
}

func toContractPage(p domain.Page) contract.Page {
	return contract.Page{
		Slug:      p.Slug,
		Title:     p.Title,
		Body:      p.Body,
		UpdatedAt: p.UpdatedAt,
	}
}

func toContractKey(k domain.APIKey) contract.Key {
	return contract.Key{
		ID:        k.ID,
		Name:      k.Name,
		Prefix:    k.Prefix,
		CreatedAt: k.CreatedAt.UTC().Format("2006-01-02T15:04:05Z"),
		Token:     k.Token,
	}
}
