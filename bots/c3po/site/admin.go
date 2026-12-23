package main

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// QueueRow is one essay line on the queue page.
type QueueRow struct {
	Slug  string
	Title string
	When  string
	Up    bool
	Down  bool
}

// DayOption is one weekday in the schedule form.
type DayOption struct {
	Value    int
	Name     string
	Selected bool
}

// ScheduleView fills the schedule form and its one-line rule.
type ScheduleView struct {
	Days []DayOption
	Time string
	Zone string
	Rule string
}

func (s *server) gate(w http.ResponseWriter, r *http.Request) (View, bool) {
	email, csrf, ok := s.readSession(r)
	if !ok {
		http.Redirect(w, r, "/admin/login", http.StatusFound)
		return View{}, false
	}
	v, err := s.base(r)
	if err != nil {
		http.Error(w, "the site record is missing", http.StatusInternalServerError)
		return View{}, false
	}
	v.Email = email
	v.CSRF = csrf
	v.Saved = r.URL.Query().Get("saved") == "1"
	v.Title = "Admin"
	return v, true
}

func formOK(w http.ResponseWriter, r *http.Request, csrf string) bool {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "could not read the form", http.StatusBadRequest)
		return false
	}
	if !sameToken(r.FormValue("csrf"), csrf) {
		http.Error(w, "the form expired", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *server) adminHome(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	n, err := s.subscriberCount(r.Context())
	if err != nil {
		http.Error(w, "could not count subscribers", http.StatusInternalServerError)
		return
	}
	v.SubCount = n
	s.render(w, "page-admin-home", v)
}

func (s *server) editLanding(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	v.QuoteSlots = padQuotes(v.Home.Quotes)
	v.SocialSlots = padSocials(v.Home.Socials)
	v.Title = "Landing"
	s.render(w, "page-admin-landing", v)
}

func (s *server) saveLanding(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	if err := r.ParseMultipartForm(28 << 20); err != nil {
		http.Error(w, "could not read the form", http.StatusBadRequest)
		return
	}
	if !sameToken(r.FormValue("csrf"), v.CSRF) {
		http.Error(w, "the form expired", http.StatusBadRequest)
		return
	}
	home, err := homeFromForm(r, v.Home)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.storeUpload(r, "portrait", &home.Portrait); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.storeUpload(r, "cover", &home.Cover); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	home, err = normalizeHome(home)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.saveHome(r.Context(), home); err != nil {
		http.Error(w, "could not save the landing page", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/landing?saved=1", http.StatusSeeOther)
}

func homeFromForm(r *http.Request, current Home) (Home, error) {
	home := Home{
		BrandFull: r.FormValue("brand_full"), BrandShort: r.FormValue("brand_short"),
		MetaTitle: r.FormValue("meta_title"), MetaDescription: r.FormValue("meta_description"),
		Hero: r.FormValue("hero"), Lede: r.FormValue("lede"), Praise: r.FormValue("praise"),
		AboutHeading: r.FormValue("about_heading"), AboutText: r.FormValue("about_text"),
		CTATitle: r.FormValue("cta_title"), CTALede: r.FormValue("cta_lede"), CTAFine: r.FormValue("cta_fine"),
		FooterName: r.FormValue("footer_name"), Portrait: current.Portrait, Cover: current.Cover,
		Resource: Resource{
			Heading: r.FormValue("resource_heading"), Title: r.FormValue("resource_title"),
			Sub: r.FormValue("resource_sub"), CTA: r.FormValue("resource_cta"), Href: r.FormValue("resource_href"),
		},
	}
	for i := 0; i < 6; i++ {
		home.Quotes = append(home.Quotes, Quote{
			Quote: r.FormValue("quote_" + strconv.Itoa(i)),
			Name:  r.FormValue("name_" + strconv.Itoa(i)),
			Work:  r.FormValue("work_" + strconv.Itoa(i)),
		})
	}
	for i := 0; i < 4; i++ {
		home.Socials = append(home.Socials, Social{
			Label: r.FormValue("social_label_" + strconv.Itoa(i)),
			URL:   r.FormValue("social_url_" + strconv.Itoa(i)),
		})
	}
	return home, nil
}

func (s *server) storeUpload(r *http.Request, field string, dest *string) error {
	file, _, err := r.FormFile(field)
	if errors.Is(err, http.ErrMissingFile) {
		return nil
	}
	if err != nil {
		return err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxPhotoBytes+1))
	if err != nil {
		return err
	}
	jpegBytes, err := preparePhoto(raw)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.cfg.MediaDir, 0o700); err != nil {
		return err
	}
	for _, ext := range []string{".png", ".webp", ".heic"} {
		_ = os.Remove(filepath.Join(s.cfg.MediaDir, field+ext))
	}
	name := field + ".jpg"
	if err := os.WriteFile(filepath.Join(s.cfg.MediaDir, name), jpegBytes, 0o600); err != nil {
		return err
	}
	*dest = "/media/" + name
	return nil
}

func (s *server) editPosts(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	s.renderQueue(w, r, v)
}

func (s *server) renderQueue(w http.ResponseWriter, r *http.Request, v View) {
	cad, err := s.loadCadence(r.Context(), s.db)
	if err != nil {
		http.Error(w, "could not load the schedule", http.StatusInternalServerError)
		return
	}
	posts, err := s.allPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	v.Queue, v.Out = queueRows(posts, cad.Zone, time.Now())
	v.Schedule = scheduleView(cad)
	v.Title = "Essays"
	s.render(w, "page-admin-posts", v)
}

// queueRows splits essays, newest first, into the queue (soonest first) and the essays already out.
func queueRows(posts []Post, loc *time.Location, now time.Time) ([]QueueRow, []QueueRow) {
	var queue, out []QueueRow
	for _, post := range posts {
		if post.PublishedAt == nil {
			continue
		}
		row := QueueRow{Slug: post.Slug, Title: post.Title, When: whenText(*post.PublishedAt, loc)}
		if post.PublishedAt.After(now) {
			queue = append([]QueueRow{row}, queue...)
		} else {
			out = append(out, row)
		}
	}
	for i := range queue {
		queue[i].Up = i > 0
		queue[i].Down = i < len(queue)-1
	}
	return queue, out
}

func scheduleView(c cadence) ScheduleView {
	view := ScheduleView{Time: c.clock(), Zone: c.Zone.String(), Rule: c.rule()}
	for day := time.Sunday; day <= time.Saturday; day++ {
		view.Days = append(view.Days, DayOption{Value: int(day), Name: day.String(), Selected: day == c.Weekday})
	}
	return view
}

func (s *server) saveSchedule(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	c, err := parseCadence(r.FormValue("publish_weekday"), r.FormValue("publish_time"), r.FormValue("publish_zone"))
	if err != nil {
		v.Error = sentence(err)
		s.renderQueue(w, r, v)
		return
	}
	if _, err := s.saveCadence(r.Context(), c); err != nil {
		queueFailed(w, err)
		return
	}
	http.Redirect(w, r, "/admin/posts?saved=1", http.StatusSeeOther)
}

func sentence(err error) string {
	text := []rune(strings.TrimSuffix(err.Error(), "."))
	if len(text) == 0 {
		return ""
	}
	text[0] = unicode.ToUpper(text[0])
	return string(text) + "."
}

func queueFailed(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errNoMove):
		http.Error(w, err.Error(), http.StatusBadRequest)
	case errors.Is(err, errQueueMoved):
		http.Error(w, "the queue changed while saving, try again", http.StatusConflict)
	default:
		http.Error(w, "could not save the queue", http.StatusInternalServerError)
	}
}

func (s *server) newPost(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	s.showNew(w, r, v, "")
}

// showNew renders the writer for a new essay with the slot it would take now.
func (s *server) showNew(w http.ResponseWriter, r *http.Request, v View, sheet string) {
	cad, err := s.loadCadence(r.Context(), s.db)
	if err != nil {
		http.Error(w, "could not load the schedule", http.StatusInternalServerError)
		return
	}
	posts, err := s.allPosts(r.Context())
	if err != nil {
		http.Error(w, "could not load essays", http.StatusInternalServerError)
		return
	}
	slot := planNew(itemsOf(posts), nil, "", cad, time.Now())
	v.When = "Publishes " + whenText(slot.At, cad.Zone)
	v.Creating = true
	v.Sheet = sheet
	v.Title = "New essay"
	s.render(w, "page-admin-writer", v)
}

func (s *server) showEdit(w http.ResponseWriter, r *http.Request, v View, post Post, sheet string) {
	cad, err := s.loadCadence(r.Context(), s.db)
	if err != nil {
		http.Error(w, "could not load the schedule", http.StatusInternalServerError)
		return
	}
	v.Post = post
	v.Sheet = sheet
	v.When = publishLine(*post.PublishedAt, cad.Zone, time.Now())
	v.Title = post.Title
	s.render(w, "page-admin-writer", v)
}

func publishLine(at time.Time, loc *time.Location, now time.Time) string {
	if at.After(now) {
		return "Publishes " + whenText(at, loc)
	}
	return "Already published " + whenText(at, loc)
}

func itemsOf(posts []Post) []queueItem {
	out := make([]queueItem, 0, len(posts))
	for _, post := range posts {
		if post.PublishedAt != nil {
			out = append(out, queueItem{Slug: post.Slug, Title: post.Title, At: *post.PublishedAt})
		}
	}
	return out
}

// readSheet splits the writer's text and returns a short message when it is not an essay yet.
func readSheet(sheet string) (string, string, string) {
	title, body := splitSheet(sheet)
	if title == "" {
		return "", "", "Write the title on the first line."
	}
	if body == "" {
		return "", "", "Write the essay under the title."
	}
	title, body, err := checkEssayText(title, body)
	if err != nil {
		return "", "", sentence(err)
	}
	return title, body, ""
}

func (s *server) createPost(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	sheet := r.FormValue("sheet")
	title, body, msg := readSheet(sheet)
	if msg != "" {
		v.Error = msg
		s.showNew(w, r, v, sheet)
		return
	}
	if _, _, err := s.queueNew(r.Context(), title, body); err != nil {
		queueFailed(w, err)
		return
	}
	http.Redirect(w, r, "/admin/posts?saved=1", http.StatusSeeOther)
}

func (s *server) editPost(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	post, ok := s.findPost(w, r)
	if !ok {
		return
	}
	s.showEdit(w, r, v, post, joinSheet(post.Title, post.Body))
}

func (s *server) findPost(w http.ResponseWriter, r *http.Request) (Post, bool) {
	post, err := s.loadPost(r.Context(), r.PathValue("slug"))
	if missing(err) {
		http.NotFound(w, r)
		return Post{}, false
	}
	if err != nil || post.PublishedAt == nil {
		http.Error(w, "could not load the essay", http.StatusInternalServerError)
		return Post{}, false
	}
	return post, true
}

func (s *server) savePostForm(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	post, ok := s.findPost(w, r)
	if !ok {
		return
	}
	sheet := r.FormValue("sheet")
	title, body, msg := readSheet(sheet)
	if msg != "" {
		v.Error = msg
		s.showEdit(w, r, v, post, sheet)
		return
	}
	_, _, err := s.queueEdit(r.Context(), post.Slug, title, body)
	if missing(err) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		queueFailed(w, err)
		return
	}
	http.Redirect(w, r, "/admin/posts?saved=1", http.StatusSeeOther)
}

func (s *server) deletePostForm(w http.ResponseWriter, r *http.Request) {
	s.queueAction(w, r, func(slug string) error {
		_, err := s.queueDelete(r.Context(), slug)
		return err
	})
}

func (s *server) movePostUp(w http.ResponseWriter, r *http.Request) {
	s.queueAction(w, r, func(slug string) error {
		_, err := s.queueSwap(r.Context(), slug, -1)
		return err
	})
}

func (s *server) movePostDown(w http.ResponseWriter, r *http.Request) {
	s.queueAction(w, r, func(slug string) error {
		_, err := s.queueSwap(r.Context(), slug, 1)
		return err
	})
}

func (s *server) queueAction(w http.ResponseWriter, r *http.Request, act func(slug string) error) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	err := act(r.PathValue("slug"))
	if missing(err) {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		queueFailed(w, err)
		return
	}
	http.Redirect(w, r, "/admin/posts", http.StatusSeeOther)
}

func (s *server) editPages(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	pages, err := s.listPages(r.Context())
	if err != nil {
		http.Error(w, "could not load pages", http.StatusInternalServerError)
		return
	}
	v.Pages = pages
	v.Title = "Pages"
	s.render(w, "page-admin-pages", v)
}

func (s *server) createPage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	page, err := normalizePage(Page{Slug: r.FormValue("slug"), Title: r.FormValue("title"), Body: ""})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.savePage(r.Context(), page); err != nil {
		http.Error(w, "could not save the page", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/pages/"+page.Slug+"?saved=1", http.StatusSeeOther)
}

func (s *server) editPage(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	page, err := s.loadPage(r.Context(), r.PathValue("slug"))
	if missing(err) || page.Slug == "home" {
		http.NotFound(w, r)
		return
	}
	if err != nil {
		http.Error(w, "could not load the page", http.StatusInternalServerError)
		return
	}
	v.Page = page
	v.CanDelete = isGuide(page.Slug)
	v.Title = page.Title
	s.render(w, "page-admin-page", v)
}

func (s *server) savePageForm(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	page, err := normalizePage(Page{Slug: r.PathValue("slug"), Title: r.FormValue("title"), Body: r.FormValue("body")})
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := s.savePage(r.Context(), page); err != nil {
		http.Error(w, "could not save the page", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/pages/"+page.Slug+"?saved=1", http.StatusSeeOther)
}

func (s *server) deletePageForm(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	slug := r.PathValue("slug")
	if !isGuide(slug) {
		http.Error(w, "that page stays", http.StatusBadRequest)
		return
	}
	if err := s.deletePage(r.Context(), slug); err != nil {
		http.Error(w, "could not delete the page", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/pages?saved=1", http.StatusSeeOther)
}

func (s *server) editKeys(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok {
		return
	}
	s.renderKeys(w, r, v, "")
}

func (s *server) renderKeys(w http.ResponseWriter, r *http.Request, v View, fresh string) {
	keys, err := s.listKeys(r.Context())
	if err != nil {
		http.Error(w, "could not load keys", http.StatusInternalServerError)
		return
	}
	v.Keys = keys
	v.NewKey = fresh
	v.Title = "API key"
	s.render(w, "page-admin-keys", v)
}

func (s *server) createKeyForm(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	if err := requireLen("name", name, 40); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	token, err := newAPIKey()
	if err != nil {
		http.Error(w, "could not create a key", http.StatusInternalServerError)
		return
	}
	prefix := token
	if len(prefix) > 12 {
		prefix = prefix[:12]
	}
	if _, err := s.insertKey(r.Context(), name, prefix, hashKey(token)); err != nil {
		http.Error(w, "could not create a key", http.StatusInternalServerError)
		return
	}
	s.renderKeys(w, r, v, token)
}

func (s *server) deleteKeyForm(w http.ResponseWriter, r *http.Request) {
	v, ok := s.gate(w, r)
	if !ok || !formOK(w, r, v.CSRF) {
		return
	}
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	if err := s.deleteKey(r.Context(), id); err != nil {
		http.Error(w, "could not revoke the key", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/admin/keys?saved=1", http.StatusSeeOther)
}
