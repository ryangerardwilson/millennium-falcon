package release

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

type fakeWorker struct {
	replies []string
	prompts []string
}

func (f *fakeWorker) Run(_ context.Context, prompt string) (string, error) {
	f.prompts = append(f.prompts, prompt)
	idx := len(f.prompts) - 1
	if idx < len(f.replies) {
		return f.replies[idx], nil
	}
	return f.replies[len(f.replies)-1], nil
}

type fakePublisher struct {
	recent    []string
	existing  []ReleasePayload
	published []ReleasePayload
}

func (f *fakePublisher) RecentTitles(_ int) ([]string, error) {
	return f.recent, nil
}

func (f *fakePublisher) PublishedForDate(dateKey string) (PublishedRelease, bool, error) {
	for _, r := range append(f.existing, f.published...) {
		if r.Status == "published" && r.DateKey == dateKey {
			return PublishedRelease{Slug: r.Slug, Title: r.Title, Status: r.Status}, true, nil
		}
	}
	return PublishedRelease{}, false, nil
}

func (f *fakePublisher) PublishRelease(in ReleasePayload) (PublishedRelease, error) {
	f.published = append(f.published, in)
	return PublishedRelease{Slug: in.Slug, Title: in.Title, Status: in.Status}, nil
}

func TestHarvesterExcludesADEAndAbstractsPrivateReposAndReadsOpenSpec(t *testing.T) {
	now := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)
	specBody := base64.StdEncoding.EncodeToString([]byte("# OpenSpec Proposal\nIntroduce single-owner state machine."))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/user/repos":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"name": "millennium-falcon", "full_name": "ryangerardwilson/millennium-falcon",
					"private": false, "pushed_at": now.Add(-2 * time.Hour),
					"owner": map[string]string{"login": "ryangerardwilson"},
				},
				{
					"name": "MONO-REPO", "full_name": "american-dream-enterprises/MONO-REPO",
					"private": true, "pushed_at": now.Add(-1 * time.Hour),
					"owner": map[string]string{"login": "american-dream-enterprises"},
				},
				{
					"name": "genie-serviceability", "full_name": "wiom-tech/genie-serviceability",
					"private": true, "pushed_at": now.Add(-3 * time.Hour),
					"owner": map[string]string{"login": "wiom-tech"},
				},
			})
		case r.URL.Path == "/repos/ryangerardwilson/millennium-falcon/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"sha": "aaa1111122223333", "html_url": "https://github.com/ryangerardwilson/millennium-falcon/commit/aaa11111", "commit": map[string]any{"message": "feat: add boundary gate", "author": map[string]any{"name": "Ryan", "date": now.Add(-2 * time.Hour)}}},
				{"sha": "bbb0000000000000", "commit": map[string]any{"message": "bump version to 9.6.0"}},
			})
		case r.URL.Path == "/repos/ryangerardwilson/millennium-falcon/commits/aaa1111122223333":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sha": "aaa1111122223333", "html_url": "https://github.com/ryangerardwilson/millennium-falcon/commit/aaa11111",
				"commit": map[string]any{"message": "feat: add boundary gate", "author": map[string]any{"name": "Ryan", "date": now.Add(-2 * time.Hour)}},
				"stats":  map[string]int{"additions": 80, "deletions": 12},
				"files": []map[string]any{
					{"filename": "go.sum", "status": "modified", "patch": "noise"},
					{"filename": "openspec/changes/boundary/proposal.md", "status": "added", "additions": 10, "patch": "+proposal"},
					{"filename": "internal/gate/gate.go", "status": "modified", "additions": 70, "patch": "+func Enforce() {}"},
				},
			})
		case r.URL.Path == "/repos/ryangerardwilson/millennium-falcon/contents/openspec/changes/boundary/proposal.md":
			_ = json.NewEncoder(w).Encode(map[string]string{"encoding": "base64", "content": specBody})
		case r.URL.Path == "/repos/wiom-tech/genie-serviceability/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"sha": "ccc9999988887777", "commit": map[string]any{"message": "refactor: unify state ownership", "author": map[string]any{"name": "Ryan", "date": now.Add(-3 * time.Hour)}}},
			})
		case r.URL.Path == "/repos/wiom-tech/genie-serviceability/commits/ccc9999988887777":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sha": "ccc9999988887777",
				"commit": map[string]any{"message": "refactor: unify state ownership", "author": map[string]any{"name": "Ryan", "date": now.Add(-3 * time.Hour)}},
				"stats":  map[string]int{"additions": 40, "deletions": 30},
				"files":  []map[string]any{{"filename": "pkg/state/owner.go", "status": "modified", "patch": "+type Owner struct{}"}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	cfg := coreconfig.C3POReleaseNotesConfig{
		Sources: []coreconfig.C3POGitHubSource{
			{Name: "personal", TokenItem: "GH_PERSONAL_PAT", Owners: []string{"ryangerardwilson", "wiom-tech"}, Exclude: []string{"american-dream-enterprises/*", "*/MONO-REPO"}},
		},
	}
	h := &Harvester{
		BaseURL: srv.URL,
		HTTP:    srv.Client(),
		Tokens:  func(_, _ string) (string, error) { return "test-token", nil },
	}
	dos, err := h.Harvest(context.Background(), cfg, "2026-12-27", now.Add(-24*time.Hour), now)
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if len(dos.Commits) != 2 {
		t.Fatalf("expected 2 qualifying commits (skipping bump & ADE MONO-REPO), got %d: %+v", len(dos.Commits), dos.Commits)
	}
	if dos.Commits[0].Visibility != "public" || len(dos.Commits[0].OpenSpecDocs) != 1 {
		t.Fatalf("expected public commit with 1 OpenSpec doc, got %+v", dos.Commits[0])
	}
	if len(dos.Commits[0].Files) != 2 {
		t.Fatalf("expected go.sum filtered out, got files: %+v", dos.Commits[0].Files)
	}
	if dos.Commits[1].Visibility != "abstract" {
		t.Fatalf("private repo must be abstract, got %+v", dos.Commits[1])
	}
}

func TestPipelineRedactionRepairAndPublish(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	now := time.Date(2026, 12, 27, 5, 0, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/user/repos":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"name": "genie-serviceability", "full_name": "wiom-tech/genie-serviceability", "private": true, "pushed_at": now.Add(-time.Hour), "owner": map[string]string{"login": "wiom-tech"}},
			})
		case "/repos/wiom-tech/genie-serviceability/commits":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"sha": "ddd11112222", "commit": map[string]any{"message": "refactor: single state owner", "author": map[string]any{"name": "Ryan", "date": now.Add(-time.Hour)}}},
			})
		case "/repos/wiom-tech/genie-serviceability/commits/ddd11112222":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"sha": "ddd11112222", "commit": map[string]any{"message": "refactor: single state owner", "author": map[string]any{"name": "Ryan", "date": now.Add(-time.Hour)}},
				"stats": map[string]int{"additions": 50, "deletions": 20},
				"files": []map[string]any{{"filename": "state.go", "status": "modified", "patch": "+// single owner"}},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	leakedBody := strings.Repeat("In wiom-tech/genie-serviceability we unified state ownership cleanly so agents stop duplicating fields. ", 4)
	cleanBody := strings.Repeat("In a production workflow service we unified state ownership behind one typed coordinator so coding agents stop duplicating transient state across packages. ", 4)

	worker := &fakeWorker{
		replies: []string{
			`{"decision":"publish","reason":"strong invariant refactor","angle":"single-owner state","selected_shas":["ddd11112"]}`,
			`{"title":"Why Single-Owner State Beats Agent Drift","subtitle":"Keeping invariants intact.","slug":"single-owner-state","body":"` + leakedBody + `","tags":["invariants"],"repos":["wiom-tech/genie-serviceability"],"minutes":4}`,
			`{"title":"Why Single-Owner State Beats Agent Drift","subtitle":"Keeping invariants intact.","slug":"single-owner-state","body":"` + cleanBody + `","tags":["invariants"],"repos":["wiom-tech/genie-serviceability"],"minutes":4}`,
		},
	}
	pub := &fakePublisher{recent: []string{"Yesterday's Log"}}

	pipe := &Pipeline{
		Layout: layout,
		Config: coreconfig.C3POReleaseNotesConfig{
			PublishMode: "publish",
			Sources:     []coreconfig.C3POGitHubSource{{Name: "wiom", TokenItem: "GH_WIOM_PAT", Owners: []string{"wiom-tech"}, Visibility: "abstract"}},
		},
		Harvester: &Harvester{
			BaseURL: srv.URL,
			HTTP:    srv.Client(),
			Tokens:  func(_, _ string) (string, error) { return "tok", nil },
		},
		Worker:    worker,
		Publisher: pub,
	}

	res, err := pipe.Run(context.Background(), RunOptions{Now: now, DateKey: "2026-12-27"})
	if err != nil {
		t.Fatalf("Pipeline.Run: %v", err)
	}
	if res.Decision != "published" || len(pub.published) != 1 {
		t.Fatalf("expected 1 published release, got res=%+v published=%d", res, len(pub.published))
	}
	if len(pub.published[0].Repos) != 0 {
		t.Fatalf("private repo must be stripped from repos metadata, got %v", pub.published[0].Repos)
	}
	if len(worker.prompts) != 3 {
		t.Fatalf("expected 3 worker calls (select + author + redaction repair), got %d", len(worker.prompts))
	}
	if _, err := os.Stat(filepath.Join(res.ArtifactDir, "article.md")); err != nil {
		t.Fatalf("missing article.md artifact: %v", err)
	}
}

func TestInstallTimerWritesUnits(t *testing.T) {
	home := t.TempDir()
	layout := paths.Resolve(home)
	var calls [][]string
	msg, err := InstallTimer(layout, coreconfig.C3POReleaseNotesConfig{}, "/home/ryan/.mf/bin/mf", func(args []string) (string, error) {
		calls = append(calls, args)
		return "ok", nil
	})
	if err != nil {
		t.Fatalf("InstallTimer: %v", err)
	}
	if !strings.Contains(msg, TimerUnit) || !strings.Contains(msg, "*:00:00") {
		t.Fatalf("unexpected msg: %s", msg)
	}
	unitDir := filepath.Join(home, ".config", "systemd", "user")
	timerRaw, err := os.ReadFile(filepath.Join(unitDir, TimerUnit))
	if err != nil {
		t.Fatalf("read timer: %v", err)
	}
	if !strings.Contains(string(timerRaw), "OnCalendar=*-*-* *:00:00") {
		t.Fatalf("timer missing hourly schedule:\n%s", string(timerRaw))
	}
	svcRaw, err := os.ReadFile(filepath.Join(unitDir, ServiceUnit))
	if err != nil {
		t.Fatalf("read service: %v", err)
	}
	if !strings.Contains(string(svcRaw), "ExecStart=/home/ryan/.mf/bin/mf c3po release run") {
		t.Fatalf("service missing exec start:\n%s", string(svcRaw))
	}
}
