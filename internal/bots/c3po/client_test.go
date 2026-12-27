package c3po

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestClientReleasesRoundTrip(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer rgw_test" {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/api/v1/releases":
			var in Release
			_ = json.NewDecoder(r.Body).Decode(&in)
			in.Slug = "2026-12-27-test"
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(in)
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/releases":
			_ = json.NewEncoder(w).Encode([]Release{{Slug: "2026-12-27-test", Title: "Test", Status: "published"}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	c := &Client{Origin: srv.URL, Token: "rgw_test", HTTP: srv.Client()}
	created, err := c.CreateRelease(Release{DateKey: "2026-12-27", Title: "Test", Body: "Hello", Status: "published"})
	if err != nil || created.Slug != "2026-12-27-test" {
		t.Fatalf("CreateRelease = %+v, %v", created, err)
	}
	list, err := c.ListReleases()
	if err != nil || len(list) != 1 {
		t.Fatalf("ListReleases = %+v, %v", list, err)
	}
}

func TestReleaseDocRoundTrip(t *testing.T) {
	in := Release{
		DateKey:  "2026-12-27",
		Title:    "Growing With Taste",
		Subtitle: "Why boundaries beat churn.",
		Status:   "published",
		Tags:     []string{"architecture", "agents"},
		Repos:    []string{"ryangerardwilson/millennium-falcon"},
		Body:     "## The Tension\n\nBody text.",
	}
	doc := formatReleaseDoc(in)
	got, err := parseReleaseDoc(doc)
	if err != nil {
		t.Fatalf("parseReleaseDoc: %v", err)
	}
	if got.Title != in.Title || got.Status != in.Status || len(got.Tags) != 2 || got.Body != in.Body {
		t.Fatalf("roundtrip mismatch: %+v", got)
	}
}

func TestRunHelpListsReleaseCommands(t *testing.T) {
	var out, errBuf bytes.Buffer
	code := Run([]string{"help"}, &out, &errBuf)
	if code != 0 {
		t.Fatalf("help exit = %d", code)
	}
	if !strings.Contains(out.String(), "release run") || !strings.Contains(out.String(), "editorial") {
		t.Fatalf("help missing release commands:\n%s", out.String())
	}
}
