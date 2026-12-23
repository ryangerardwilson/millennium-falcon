package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionRoundTrip(t *testing.T) {
	exp := time.Now().Add(time.Hour).Unix()
	token := sealSession("secret", adminEmail, "csrf", exp)
	email, csrf, ok := openSession("secret", token, time.Now().Unix())
	if !ok || email != adminEmail || csrf != "csrf" {
		t.Fatalf("session %q %q %v", email, csrf, ok)
	}
	if _, _, ok := openSession("other", token, time.Now().Unix()); ok {
		t.Fatal("accepted a bad secret")
	}
	old := sealSession("secret", adminEmail, "csrf", time.Now().Add(-time.Hour).Unix())
	if _, _, ok := openSession("secret", old, time.Now().Unix()); ok {
		t.Fatal("accepted an expired session")
	}
	other := sealSession("secret", "someone@example.com", "csrf", exp)
	if _, _, ok := openSession("secret", other, time.Now().Unix()); ok {
		t.Fatal("accepted another email")
	}
}

func TestMarkdownEscapes(t *testing.T) {
	out := string(markdown("<script>alert(1)</script>\n\n**bold** and *lean*\n\n- [home](/about)\n- [bad](javascript:alert(1))"))
	if strings.Contains(out, "<script>") {
		t.Fatal(out)
	}
	if !strings.Contains(out, "<strong>bold</strong>") || !strings.Contains(out, "<em>lean</em>") {
		t.Fatal(out)
	}
	if !strings.Contains(out, `href="/about"`) || strings.Contains(out, "javascript:") {
		t.Fatal(out)
	}
}

func TestNormalizeHomeAndPost(t *testing.T) {
	home, err := normalizeHome(seedHome())
	if err != nil {
		t.Fatal(err)
	}
	if home.Hero == "" || len(home.Quotes) != 0 {
		t.Fatalf("%+v", home)
	}
	home.Socials = []Social{{Label: "X", URL: "http://example.com"}}
	if _, err := normalizeHome(home); err == nil {
		t.Fatal("accepted a non-https social link")
	}
	if len(seedPosts()) != 0 {
		t.Fatal("seed still ships essays")
	}
	when := time.Date(2026, 11, 21, 4, 0, 0, 0, time.FixedZone("IST", 19800))
	post, err := normalizePost(Post{Slug: "2026-11-21-one-clear-piece", Title: " One clear piece. ", Body: "\nHello.\n\nThere.\n", PublishedAt: &when, Minutes: 50})
	if err != nil || post.Title != "One clear piece." || post.Body != "Hello.\n\nThere." || post.Minutes != 1 {
		t.Fatal(err, post)
	}
	if post.PublishedAt.Location() != time.UTC || !post.PublishedAt.Equal(when) {
		t.Fatal(post.PublishedAt)
	}
	post.Slug = "Bad Slug"
	if _, err := normalizePost(post); err == nil {
		t.Fatal("accepted a bad slug")
	}
	post.Slug = "2026-11-21-one-clear-piece"
	post.PublishedAt = nil
	got, err := normalizePost(post)
	if err == nil || got.PublishedAt != nil {
		t.Fatal("invented a publish time")
	}
	if _, err := normalizePost(Post{Slug: "a", Title: "Line one\nline two", Body: "b", PublishedAt: &when}); err == nil {
		t.Fatal("accepted a two-line title")
	}
}

func TestTemplatesExecute(t *testing.T) {
	tpl, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	when := time.Date(2026, 11, 14, 0, 0, 0, 0, time.UTC)
	home, err := normalizeHome(seedHome())
	if err != nil {
		t.Fatal(err)
	}
	view := View{
		Title: "Title", Description: "Desc", Origin: "https://ryangerardwilson.com", Path: "/",
		Year: 2026, Home: home, Heading: "Essays", Query: "rule", Notice: "You are in.",
		Email: adminEmail, CSRF: "csrf", QuoteSlots: padQuotes(home.Quotes), SocialSlots: padSocials(home.Socials),
		Post:     Post{Slug: "2026-11-14-one-clear-piece", Title: "One clear piece.", Body: "Hello.\n\n**There.**", PublishedAt: &when, Minutes: 3, New: true},
		Page:     Page{Slug: "about", Title: "About", Body: "Hello."},
		Pages:    []Page{{Slug: "the-rule", Title: "A smaller rule"}},
		Posts:    []Post{{Slug: "2026-11-14-one-clear-piece", Title: "One clear piece.", PublishedAt: &when, Minutes: 3, New: true}},
		Popular:  []Post{{Slug: "2026-10-31-smaller-than-you", Title: "Smaller than you.", PublishedAt: &when, Minutes: 4}},
		Queue:    []QueueRow{{Slug: "2026-11-21-next", Title: "Next", When: "Saturday, 21 November 2026, 4:00 am IST", Down: true}, {Slug: "2026-11-28-after", Title: "After", When: "Saturday, 28 November 2026, 4:00 am IST", Up: true}},
		Out:      []QueueRow{{Slug: "2026-11-14-one-clear-piece", Title: "One clear piece.", When: "Saturday, 14 November 2026, 4:00 am IST"}},
		Schedule: scheduleView(defaultCadence()), Sheet: "One clear piece.\nHello.", When: "Publishes Saturday, 21 November 2026, 4:00 am IST",
		Keys:   []KeyRow{{ID: 1, Name: "agent", Prefix: "rgw_abc", Created: when}},
		NewKey: "rgw_secret", SubCount: 2, CanDelete: true, Saved: true,
	}
	names := []string{
		"page-home", "page-essays", "page-essay", "page-page", "page-resources", "page-search",
		"page-unsubscribe", "page-login", "page-admin-home", "page-admin-landing", "page-admin-posts",
		"page-admin-writer", "page-admin-pages", "page-admin-page", "page-admin-keys",
	}
	for _, name := range names {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, name, view); err != nil {
			t.Fatal(name, err)
		}
		if buf.Len() < 80 {
			t.Fatal(name, "short")
		}
	}
}

func TestParseEnv(t *testing.T) {
	got := parseEnv("# note\nHOST=127.0.0.1\n\nPORT = 18100\n")
	if got["HOST"] != "127.0.0.1" || got["PORT"] != "18100" {
		t.Fatal(got)
	}
}

func TestPreparePhotoJPEG(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1700, 10))
	src.Set(0, 0, color.RGBA{R: 200, A: 255})
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	out, err := preparePhoto(buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 4 || out[0] != 0xff || out[1] != 0xd8 {
		t.Fatalf("not jpeg %d", len(out))
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(out))
	if err != nil || cfg.Width != 1600 {
		t.Fatal(err, cfg.Width)
	}
	if _, err := preparePhoto([]byte("not a photo")); err == nil {
		t.Fatal("accepted text")
	}
	if !isHEIC(append([]byte{0, 0, 0, 24}, []byte("ftypheic")...)) {
		t.Fatal("missed heic")
	}
}

func TestAboutPortrait(t *testing.T) {
	tpl, err := parseTemplates()
	if err != nil {
		t.Fatal(err)
	}
	home, err := normalizeHome(seedHome())
	if err != nil {
		t.Fatal(err)
	}
	home.Portrait = "/media/portrait.jpg"
	var buf bytes.Buffer
	view := View{Home: home, Page: Page{Slug: "about", Title: "About", Body: "Hello."}, Year: 2026, Origin: "https://ryangerardwilson.com"}
	if err := tpl.ExecuteTemplate(&buf, "page-page", view); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), `class="about-portrait"`) || !strings.Contains(buf.String(), "/media/portrait.jpg") {
		t.Fatal("about page hid the portrait")
	}
	buf.Reset()
	view.Page.Slug = "privacy"
	if err := tpl.ExecuteTemplate(&buf, "page-page", view); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(buf.String(), "about-portrait") {
		t.Fatal("privacy showed the portrait")
	}
	if !strings.Contains(buf.String(), "/media/portrait.jpg") {
		t.Fatal("versioned portrait dropped the path")
	}
}

func TestMediaSrcUsesFileTime(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "portrait.jpg"), []byte("jpeg"), 0o600); err != nil {
		t.Fatal(err)
	}
	app := &server{cfg: config{MediaDir: dir}}
	got := app.mediaSrc("/media/portrait.jpg")
	if !strings.HasPrefix(got, "/media/portrait.jpg?v=") {
		t.Fatal(got)
	}
	if app.mediaSrc("../portrait.jpg") != "../portrait.jpg" {
		t.Fatal("escaped the media directory")
	}
	if safeMedia(got) != "/media/portrait.jpg" {
		t.Fatal(safeMedia(got))
	}
	tpl, err := parseTemplatesMedia(func(path string) string { return path + "?v=9" })
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	view := View{Home: Home{Portrait: "/media/portrait.jpg"}, Page: Page{Slug: "about", Title: "About", Body: "Hello."}, Year: 2026}
	if err := tpl.ExecuteTemplate(&buf, "page-page", view); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "/media/portrait.jpg?v=9") {
		t.Fatal(buf.String())
	}
}
