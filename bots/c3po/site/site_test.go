package main

import (
	"bytes"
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
	if rel.Stardate != "LOG 2026.12.27" {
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
		{"page-home", viewData{Home: home, Title: home.MetaTitle, Nav: "home", Featured: &rel, Releases: []Release{rel}}, "First Holonet Transmission"},
		{"page-logs", viewData{Home: home, Title: "Logs", Nav: "logs", Releases: []Release{rel}, AllTags: []string{"agents", "craft"}}, "First Holonet Transmission"},
		{"page-log", viewData{Home: home, Title: rel.Title, Nav: "logs", Release: &rel}, "Codebases rot when agents churn"},
		{"page-about", viewData{Home: home, Title: page.Title, Nav: "about", Page: &page}, "How I build with agents"},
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
