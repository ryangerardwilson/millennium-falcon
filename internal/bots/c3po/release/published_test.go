package release

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

func newSingleCommitGitHubServer(t *testing.T, now time.Time, hits *int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if hits != nil {
			*hits++
		}
		switch r.URL.Path {
		case "/user/repos":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"name": "millennium-falcon", "full_name": "ryangerardwilson/millennium-falcon", "private": false, "pushed_at": now.Add(-time.Hour), "owner": map[string]string{"login": "ryangerardwilson"}},
			})
		case "/repos/ryangerardwilson/millennium-falcon/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"sha": "aaa11112222", "html_url": "https://github.com/ryangerardwilson/millennium-falcon/commit/aaa11112", "commit": map[string]any{"message": "feat: add battery guard", "author": map[string]any{"name": "Ryan", "date": now.Add(-time.Hour)}}},
			})
		case "/repos/ryangerardwilson/millennium-falcon/commits/aaa11112222":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sha": "aaa11112222", "html_url": "https://github.com/ryangerardwilson/millennium-falcon/commit/aaa11112",
				"commit": map[string]any{"message": "feat: add battery guard", "author": map[string]any{"name": "Ryan", "date": now.Add(-time.Hour)}},
				"stats":  map[string]int{"additions": 60, "deletions": 10},
				"files":  []map[string]any{{"filename": "internal/batterywatch/batterywatch.go", "status": "added", "patch": "+func Run() {}"}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestPipelineWritesPublishedMarkerAndSkipsSubsequentRunsToday(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	now := time.Date(2027, 1, 2, 6, 0, 0, 0, time.UTC)

	hits := 0
	srv := newSingleCommitGitHubServer(t, now, &hits)
	defer srv.Close()

	body := strings.Repeat("A bounded emergency shutdown guard ensures local state is checkpointed before an unplugged laptop loses power abruptly. ", 3)
	worker := &fakeWorker{
		replies: []string{
			`{"decision":"publish","reason":"solid power safety guard","angle":"bounded shutdown","selected_shas":["aaa11112"]}`,
			`{"title":"Why Bounded Shutdown Beats Unclean Power Loss","subtitle":"Saving state at 5% battery.","slug":"bounded-shutdown-guard","body":"` + body + `","tags":["linux"],"repos":["ryangerardwilson/millennium-falcon"],"minutes":4}`,
		},
	}
	pub := &fakePublisher{}
	pipe := &Pipeline{
		Layout: layout,
		Config: coreconfig.C3POReleaseNotesConfig{
			PublishMode: "publish",
			Sources:     []coreconfig.C3POGitHubSource{{Name: "personal", TokenItem: "GH_PERSONAL_PAT", Owners: []string{"ryangerardwilson"}}},
		},
		Harvester: &Harvester{
			BaseURL: srv.URL,
			HTTP:    srv.Client(),
			Tokens:  func(_, _ string) (string, error) { return "tok", nil },
		},
		Worker:    worker,
		Publisher: pub,
	}

	// First run publishes and writes published.json.
	res, err := pipe.Run(context.Background(), RunOptions{Now: now, DateKey: "2027-01-02"})
	if err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if res.Decision != "published" || len(pub.published) != 1 {
		t.Fatalf("first Run = %+v, published=%d", res, len(pub.published))
	}
	m, ok := ReadPublishedMarker(layout, "2027-01-02")
	if !ok || m.Slug != "bounded-shutdown-guard" {
		t.Fatalf("marker = %+v ok=%v", m, ok)
	}

	// Second hourly run skips immediately with zero GitHub or worker calls.
	hitsBefore := hits
	promptsBefore := len(worker.prompts)
	res2, err := pipe.Run(context.Background(), RunOptions{Now: now.Add(time.Hour), DateKey: "2027-01-02"})
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if res2.Decision != "skip" || !strings.Contains(res2.Reason, "already published for 2027-01-02") {
		t.Fatalf("second Run = %+v", res2)
	}
	if hits != hitsBefore || len(worker.prompts) != promptsBefore {
		t.Fatalf("expected zero extra calls on skip: hits %d->%d prompts %d->%d", hitsBefore, hits, promptsBefore, len(worker.prompts))
	}

	// Force overrides the skip gate.
	worker.replies = append(worker.replies,
		`{"decision":"publish","reason":"forced extra post","angle":"forced","selected_shas":["aaa11112"]}`,
		`{"title":"Second Forced Post Today","subtitle":"Forced.","slug":"second-forced-post","body":"`+body+`","tags":["linux"],"repos":["ryangerardwilson/millennium-falcon"],"minutes":4}`,
	)
	res3, err := pipe.Run(context.Background(), RunOptions{Now: now.Add(2 * time.Hour), DateKey: "2027-01-02", Force: true})
	if err != nil {
		t.Fatalf("forced Run: %v", err)
	}
	if res3.Decision != "published" || len(pub.published) != 2 {
		t.Fatalf("forced Run = %+v, published=%d", res3, len(pub.published))
	}
}

func TestPipelineSkipsAndBackfillsWhenRemoteAlreadyPublishedForDate(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	now := time.Date(2027, 1, 2, 7, 0, 0, 0, time.UTC)

	hits := 0
	srv := newSingleCommitGitHubServer(t, now, &hits)
	defer srv.Close()

	worker := &fakeWorker{replies: []string{`{"decision":"publish"}`}}
	pub := &fakePublisher{
		existing: []ReleasePayload{{DateKey: "2027-01-02", Slug: "already-live", Title: "Already Live", Status: "published"}},
	}
	pipe := &Pipeline{
		Layout: layout,
		Config: coreconfig.C3POReleaseNotesConfig{
			PublishMode: "publish",
			Sources:     []coreconfig.C3POGitHubSource{{Name: "personal", TokenItem: "GH_PERSONAL_PAT", Owners: []string{"ryangerardwilson"}}},
		},
		Harvester: &Harvester{
			BaseURL: srv.URL,
			HTTP:    srv.Client(),
			Tokens:  func(_, _ string) (string, error) { return "tok", nil },
		},
		Worker:    worker,
		Publisher: pub,
	}

	res, err := pipe.Run(context.Background(), RunOptions{Now: now, DateKey: "2027-01-02"})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if res.Decision != "skip" || res.Slug != "already-live" {
		t.Fatalf("unexpected res = %+v", res)
	}
	if hits != 0 || len(worker.prompts) != 0 {
		t.Fatalf("expected zero harvester/worker calls, got hits=%d prompts=%d", hits, len(worker.prompts))
	}
	if m, ok := ReadPublishedMarker(layout, "2027-01-02"); !ok || m.Slug != "already-live" {
		t.Fatalf("expected local marker backfill, got %+v ok=%v", m, ok)
	}
}

func TestPipelineDraftDoesNotBlockLaterHourlyPublish(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	now := time.Date(2027, 1, 2, 6, 0, 0, 0, time.UTC)

	srv := newSingleCommitGitHubServer(t, now, nil)
	defer srv.Close()

	body := strings.Repeat("Draft runs and skipped runs must never write the daily published marker so subsequent hourly retries keep running. ", 3)
	worker := &fakeWorker{
		replies: []string{
			`{"decision":"publish","reason":"draft test","angle":"draft","selected_shas":["aaa11112"]}`,
			`{"title":"Draft Post Does Not Block Publishing","subtitle":"Draft only.","slug":"draft-post","body":"` + body + `","tags":["linux"],"repos":["ryangerardwilson/millennium-falcon"],"minutes":4}`,
			`{"decision":"publish","reason":"publish now","angle":"publish","selected_shas":["aaa11112"]}`,
			`{"title":"Published Post Writes Marker","subtitle":"Live now.","slug":"live-post","body":"` + body + `","tags":["linux"],"repos":["ryangerardwilson/millennium-falcon"],"minutes":4}`,
		},
	}
	pub := &fakePublisher{}
	pipe := &Pipeline{
		Layout: layout,
		Config: coreconfig.C3POReleaseNotesConfig{
			PublishMode: "publish",
			Sources:     []coreconfig.C3POGitHubSource{{Name: "personal", TokenItem: "GH_PERSONAL_PAT", Owners: []string{"ryangerardwilson"}}},
		},
		Harvester: &Harvester{
			BaseURL: srv.URL,
			HTTP:    srv.Client(),
			Tokens:  func(_, _ string) (string, error) { return "tok", nil },
		},
		Worker:    worker,
		Publisher: pub,
	}

	resDraft, err := pipe.Run(context.Background(), RunOptions{Now: now, DateKey: "2027-01-02", Draft: true})
	if err != nil {
		t.Fatalf("draft Run: %v", err)
	}
	if resDraft.Decision != "draft" {
		t.Fatalf("draft Run = %+v", resDraft)
	}
	if _, err := os.Stat(PublishedMarkerPath(layout, "2027-01-02")); !os.IsNotExist(err) {
		t.Fatalf("draft run must not create published.json, stat err=%v", err)
	}

	// Next hourly run proceeds and publishes.
	resPub, err := pipe.Run(context.Background(), RunOptions{Now: now.Add(time.Hour), DateKey: "2027-01-02"})
	if err != nil {
		t.Fatalf("publish Run: %v", err)
	}
	if resPub.Decision != "published" || resPub.Slug != "live-post" {
		t.Fatalf("publish Run = %+v", resPub)
	}
	if m, ok := ReadPublishedMarker(layout, "2027-01-02"); !ok || m.Slug != "live-post" {
		t.Fatalf("expected published marker after publish, got %+v ok=%v", m, ok)
	}
}
