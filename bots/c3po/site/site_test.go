package main

import (
	"bytes"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestMarkdownRendering(t *testing.T) {
	src := "# Heading\n\n## Sub\n\nA paragraph with **bold**, *italic*, `code`, and [link](https://example.com).\n\n> A ship's quote\n\n- item one\n- item two\n\n```go\nfunc main() {\n\tprintln(\"hi\")\n}\n```\n"
	got := string(markdown(src))
	for _, want := range []string{
		"<h1>Heading</h1>",
		"<h2>Sub</h2>",
		"<strong>bold</strong>",
		"<em>italic</em>",
		"<code>code</code>",
		`<a href="https://example.com">link</a>`,
		"<blockquote><p>A ship&#39;s quote</p></blockquote>",
		"<ul><li>item one</li><li>item two</li></ul>",
		`<div class="code-lang">go</div>`,
		"<pre><code>func main()",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("markdown output missing %q:\n%s", want, got)
		}
	}
}

func TestMarkdownRejectsJavascriptLink(t *testing.T) {
	got := string(markdown("[click](javascript:alert(1))"))
	if strings.Contains(got, "javascript:") || strings.Contains(got, "<a ") {
		t.Fatalf("unsafe link rendered: %s", got)
	}
}

func TestNormalizeReleaseDefaults(t *testing.T) {
	rel, err := normalizeRelease(Release{
		DateKey: "2026-12-27",
		Title:   "Growing a Config Schema With Taste",
		Body:    "We replaced scattered JSON blobs with one typed YAML boundary.",
		Tags:    []string{"architecture", "Go", "architecture"},
		Repos:   []string{"ryangerardwilson/millennium-falcon", "ryangerardwilson/millennium-falcon"},
	})
	if err != nil {
		t.Fatalf("normalizeRelease: %v", err)
	}
	if rel.Slug != "2026-12-27-growing-a-config-schema-with-taste" {
		t.Fatalf("slug = %q", rel.Slug)
	}
	if rel.Stardate != "2026-12-27" {
		t.Fatalf("stardate = %q", rel.Stardate)
	}
	if rel.Status != statusPublished || rel.PublishedAt == nil {
		t.Fatalf("status = %q published_at = %v", rel.Status, rel.PublishedAt)
	}
	if len(rel.Tags) != 2 || len(rel.Repos) != 1 {
		t.Fatalf("dedup failed: tags=%v repos=%v", rel.Tags, rel.Repos)
	}
}

func TestTemplatesRenderAllPages(t *testing.T) {
	tpl, err := parseTemplatesMedia(func(p string) string { return p })
	if err != nil {
		t.Fatalf("parseTemplatesMedia: %v", err)
	}
	home := seedHome()
	rel, err := normalizeRelease(Release{
		DateKey:  "2026-12-27",
		Title:    "First Holonet Transmission",
		Subtitle: "How C-3PO turns real main-branch commits into engineering release notes.",
		Body:     "## The Problem\n\nCodebases rot when agents churn without invariants.",
		Tags:     []string{"agents", "craft"},
		Repos:    []string{"ryangerardwilson/millennium-falcon"},
	})
	if err != nil {
		t.Fatalf("normalizeRelease: %v", err)
	}
	page := seedPages()[0]

	cases := []struct {
		name string
		data viewData
		want string
	}{
		{"page-home", viewData{Home: home, Title: home.MetaTitle, Nav: "home", Featured: &rel, Releases: []Release{rel}}, "falconStage"},
		{"page-logs", viewData{Home: home, Title: "Logs", Nav: "logs", Releases: []Release{rel}, AllTags: []string{"agents", "craft"}}, "First Holonet Transmission"},
		{"page-log", viewData{Home: home, Title: rel.Title, Nav: "logs", Release: &rel}, "Codebases rot when agents churn"},
		{"page-about", viewData{Home: home, Title: page.Title, Nav: "about", Page: &page}, "How I build with coding agents"},
	}
	for _, tc := range cases {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, tc.name, tc.data); err != nil {
			t.Fatalf("render %s: %v", tc.name, err)
		}
		if !strings.Contains(buf.String(), tc.want) {
			t.Fatalf("render %s missing %q", tc.name, tc.want)
		}
	}
}

func TestStrictGrayscaleTerminalFontsAndThreeJSPixelArt(t *testing.T) {
	hex6Re := regexp.MustCompile(`#([0-9a-fA-F]{6})\b`)
	hex3Re := regexp.MustCompile(`#([0-9a-fA-F]{3})\b`)
	rgbRe := regexp.MustCompile(`rgba?\(\s*(\d+)\s*,\s*(\d+)\s*,\s*(\d+)`)
	hex0xRe := regexp.MustCompile(`0x([0-9a-fA-F]{6})\b`)

	for _, rel := range []string{"web/site.css", "web/templates.html", "web/site.js", "public.go"} {
		raw, err := os.ReadFile(rel)
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		src := string(raw)
		for _, m := range hex6Re.FindAllStringSubmatch(src, -1) {
			h := strings.ToLower(m[1])
			if h[0:2] != h[2:4] || h[2:4] != h[4:6] {
				t.Errorf("%s contains non-grayscale hex color #%s", rel, m[1])
			}
		}
		for _, m := range hex3Re.FindAllStringSubmatch(src, -1) {
			h := strings.ToLower(m[1])
			if h[0] != h[1] || h[1] != h[2] {
				t.Errorf("%s contains non-grayscale short hex #%s", rel, m[1])
			}
		}
		for _, m := range hex0xRe.FindAllStringSubmatch(src, -1) {
			h := strings.ToLower(m[1])
			if h[0:2] != h[2:4] || h[2:4] != h[4:6] {
				t.Errorf("%s contains non-grayscale 0x color 0x%s", rel, m[1])
			}
		}
		for _, m := range rgbRe.FindAllStringSubmatch(src, -1) {
			if m[1] != m[2] || m[2] != m[3] {
				t.Errorf("%s contains non-grayscale rgb(%s,%s,%s)", rel, m[1], m[2], m[3])
			}
		}
	}

	css := string(siteCSS)
	if strings.Contains(css, "Newsreader") || strings.Contains(css, "Space Grotesk") || strings.Contains(css, "serif") && !strings.Contains(css, "sans-serif") {
		t.Errorf("site.css must only use terminal monospace fonts")
	}
	if !strings.Contains(css, "image-rendering: pixelated") {
		t.Errorf("site.css missing pixelated rendering for Three.js pixel art")
	}
	js := string(siteJS)
	if !strings.Contains(js, "three.module.min.js") || !strings.Contains(js, "bayer4") {
		t.Errorf("site.js missing Three.js Bayer-dithered pixel-art renderer")
	}
}

func TestPublicPagesUsePlainEnglishWithoutInternalCodenames(t *testing.T) {
	tpl, err := parseTemplatesMedia(func(p string) string { return p })
	if err != nil {
		t.Fatalf("parseTemplatesMedia: %v", err)
	}
	home := seedHome()
	page := seedPages()[0]
	jargon := []string{"c-3po", "c3po", "r2-d2", "k-2so", "l3-37", "r3-x", "millennium falcon", "holonet", "yt-1300", "subspace", "captain's dossier", "ship's log", "ship's crew"}
	for _, tc := range []struct {
		name string
		data viewData
	}{
		{"page-home", viewData{Home: home, Title: home.MetaTitle, Nav: "home"}},
		{"page-logs", viewData{Home: home, Title: "Release Notes", Nav: "logs"}},
		{"page-about", viewData{Home: home, Title: page.Title, Nav: "about", Page: &page}},
	} {
		var buf bytes.Buffer
		if err := tpl.ExecuteTemplate(&buf, tc.name, tc.data); err != nil {
			t.Fatalf("render %s: %v", tc.name, err)
		}
		lower := strings.ToLower(buf.String())
		for _, term := range jargon {
			if strings.Contains(lower, term) {
				t.Errorf("rendered %s contains internal codename/jargon %q", tc.name, term)
			}
		}
	}
}
