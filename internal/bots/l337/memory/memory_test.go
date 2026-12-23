package memory

import (
	"context"
	"encoding/json"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ryangerardwilson/nebula/s3"
)

type stubWorker struct {
	calls   int
	prompts []string
	reply   func(prompt string) (string, error)
}

func (s *stubWorker) Run(_ context.Context, prompt string) (string, error) {
	s.calls++
	s.prompts = append(s.prompts, prompt)
	return s.reply(prompt)
}

func newTestEngine(t *testing.T) (*Engine, string, string) {
	t.Helper()
	home := t.TempDir()
	s3Root := t.TempDir()
	t.Setenv("S3_ROOT", s3Root)
	t.Setenv("L337_LOCAL", "")
	cfg := Config{
		HomeDir:            home,
		DataDir:            filepath.Join(home, "data"),
		DBPath:             filepath.Join(home, "data", "l337.sqlite"),
		Bucket:             "l337",
		IndexMaxBytes:      4000,
		DreamMinObs:        3,
		DreamMinHours:      12,
		WorkerTimeout:      30,
		HarvestMaxAgeHours: 120,
		HarvestMaxSessions: 10,
	}
	eng, err := Open(cfg)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = eng.Close() })
	return eng, home, s3Root
}

func TestWorktreesShareCanonicalScope(t *testing.T) {
	tmp := t.TempDir()
	mainRepo := filepath.Join(tmp, "repo")
	wtRepo := filepath.Join(tmp, "wt")
	runGit(t, tmp, "init", "-b", "main", mainRepo)
	runGit(t, mainRepo, "config", "user.email", "test@example.com")
	runGit(t, mainRepo, "config", "user.name", "Test")
	runGit(t, mainRepo, "remote", "add", "origin", "https://github.com/example/demo-repo.git")
	if err := os.WriteFile(filepath.Join(mainRepo, "a.txt"), []byte("hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	runGit(t, mainRepo, "add", ".")
	runGit(t, mainRepo, "commit", "-m", "init")
	runGit(t, mainRepo, "worktree", "add", "-b", "feat", wtRepo)

	s1 := ResolveWorkspaceScope(mainRepo)
	s2 := ResolveWorkspaceScope(wtRepo)
	if s1 == "" || s1 != s2 {
		t.Fatalf("scopes differ: main=%q wt=%q", s1, s2)
	}
	if !strings.HasPrefix(s1, "workspaces/demo-repo-") {
		t.Fatalf("unexpected scope prefix: %q", s1)
	}
}

func TestRememberSearchForgetAndS3Sync(t *testing.T) {
	eng, _, _ := newTestEngine(t)
	ctx := context.Background()

	key, err := eng.Remember(ctx, GlobalScope, "operator", "Prefer small Go functions with low complexity")
	if err != nil {
		t.Fatalf("Remember: %v", err)
	}
	exists, err := s3.Exists(ctx, "l337", key)
	if err != nil || !exists {
		t.Fatalf("expected object %s in s3, exists=%v err=%v", key, exists, err)
	}
	hits, err := eng.Search("small Go functions", GlobalScope, 5)
	if err != nil || len(hits) != 1 || hits[0].Key != key {
		t.Fatalf("Search got %+v err=%v", hits, err)
	}
	idx, err := eng.RenderIndex("")
	if err != nil || !strings.Contains(idx, "Prefer small Go functions") {
		t.Fatalf("RenderIndex missing note: %q err=%v", idx, err)
	}
	removed, err := eng.Forget(ctx, key, GlobalScope)
	if err != nil || len(removed) != 1 {
		t.Fatalf("Forget got %v err=%v", removed, err)
	}
	exists, _ = s3.Exists(ctx, "l337", key)
	if exists {
		t.Fatalf("expected %s deleted from s3", key)
	}
}

func TestHarvestFourAgentsAndSkipInternalSentinel(t *testing.T) {
	eng, home, _ := newTestEngine(t)
	ctx := context.Background()

	// 1. Claude transcript
	claudeFile := filepath.Join(home, ".claude", "projects", "-work-proj", "sess-c.jsonl")
	writeLines(t, claudeFile,
		`{"type":"user","cwd":"/work/proj","message":{"role":"user","content":"Always run GOWORK=off go test ./..."}}`,
		`{"type":"assistant","cwd":"/work/proj","message":{"role":"assistant","content":[{"type":"text","text":"Got it."}]}}`,
	)
	// 2. Codex transcript
	codexFile := filepath.Join(home, ".codex", "sessions", "2026", "12", "22", "rollout-1.jsonl")
	writeLines(t, codexFile,
		`{"type":"session_meta","payload":{"cwd":"/work/proj"}}`,
		`{"type":"response_item","payload":{"type":"message","role":"user","content":[{"type":"input_text","text":"Keep commits small"}]}}`,
	)
	// 3. Grok transcript
	grokFile := filepath.Join(home, ".grok", "sessions", url.PathEscape("/work/proj"), "sess-g", "chat_history.jsonl")
	writeLines(t, grokFile,
		`{"type":"user","content":"Never use rm directly"}`,
		`{"type":"user","synthetic_reason":"system_reminder","content":"ignore me"}`,
		`{"type":"assistant","content":"Understood."}`,
	)
	// 4. Agy normal transcript + Agy internal sentinel transcript
	agyFile := filepath.Join(home, ".gemini", "antigravity-cli", "brain", "conv-1", ".system_generated", "logs", "transcript.jsonl")
	writeLines(t, agyFile,
		`{"type":"USER_INPUT","content":"<USER_REQUEST>\nUse nebula s3 for durable sync\n</USER_REQUEST>"}`,
		`{"type":"PLANNER_RESPONSE","content":"Will use nebula s3."}`,
	)
	agyInternal := filepath.Join(home, ".gemini", "antigravity-cli", "brain", "conv-internal", ".system_generated", "logs", "transcript.jsonl")
	writeLines(t, agyInternal,
		`{"type":"USER_INPUT","content":"<!-- l337:internal -->\nextract observations"}`,
		`{"type":"PLANNER_RESPONSE","content":"{\"observations\":[]}"}`,
	)

	worker := &stubWorker{
		reply: func(_ string) (string, error) {
			out, _ := json.Marshal(map[string]any{
				"observations": []map[string]string{
					{"scope": "global", "kind": "habit", "title": "Go Tests", "body": "Run GOWORK=off go test ./..."},
				},
			})
			return string(out), nil
		},
	}
	eng.SetWorker(worker)

	rep, err := eng.Harvest(ctx)
	if err != nil {
		t.Fatalf("Harvest: %v", err)
	}
	if rep.SessionsScanned != 4 || rep.SessionsSkipped != 1 || rep.Observations != 4 {
		t.Fatalf("unexpected harvest report: %+v", rep)
	}
	if worker.calls != 4 {
		t.Fatalf("worker calls = %d, want 4", worker.calls)
	}

	// Second harvest with no new turns must not invoke the worker at all.
	rep2, err := eng.Harvest(ctx)
	if err != nil {
		t.Fatalf("second Harvest: %v", err)
	}
	if rep2.SessionsScanned != 0 || worker.calls != 4 {
		t.Fatalf("idle harvest invoked worker: rep=%+v calls=%d", rep2, worker.calls)
	}
}

func TestDreamConsolidationAndGating(t *testing.T) {
	eng, _, _ := newTestEngine(t)
	ctx := context.Background()

	if _, err := eng.Remember(ctx, GlobalScope, "claude", "Keep functions under 30 CC"); err != nil {
		t.Fatal(err)
	}
	worker := &stubWorker{
		reply: func(_ string) (string, error) {
			return "```json\n{\"topics\":[{\"slug\":\"coding-style\",\"content\":\"# Coding Style\\n\\n- Keep functions under 30 CC.\"}],\"delete_topics\":[]}\n```", nil
		},
	}
	eng.SetWorker(worker)

	// Gate requires 3 observations; 1 observation without --force should skip.
	repSkip, err := eng.Dream(ctx, false, GlobalScope)
	if err != nil {
		t.Fatalf("gated Dream: %v", err)
	}
	if len(repSkip.ScopesSkipped) != 1 || worker.calls != 0 {
		t.Fatalf("expected dream gate skip, got %+v calls=%d", repSkip, worker.calls)
	}

	// Forced dream consolidates inbox into topics and archives inbox.
	rep, err := eng.Dream(ctx, true, GlobalScope)
	if err != nil {
		t.Fatalf("forced Dream: %v", err)
	}
	if rep.TopicsWritten != 1 || rep.InboxArchived != 1 {
		t.Fatalf("unexpected dream report: %+v", rep)
	}
	body, err := eng.ReadFile("global/topics/coding-style.md")
	if err != nil || !strings.Contains(body, "under 30 CC") {
		t.Fatalf("topic missing: %q err=%v", body, err)
	}
	hits, err := eng.Search("under 30 CC", GlobalScope, 5)
	if err != nil || len(hits) != 1 || hits[0].Key != "global/topics/coding-style.md" {
		t.Fatalf("FTS5 search after dream got %+v err=%v", hits, err)
	}
}

func TestImportGrok(t *testing.T) {
	eng, home, _ := newTestEngine(t)
	ctx := context.Background()

	grokTopic := filepath.Join(home, ".grok", "memory-v2", "global", "topics", "style.md")
	if err := os.MkdirAll(filepath.Dir(grokTopic), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grokTopic, []byte("# Style\n\nUse crisp specs.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	n, err := eng.ImportGrok(ctx, "")
	if err != nil || n != 1 {
		t.Fatalf("ImportGrok n=%d err=%v", n, err)
	}
	hits, err := eng.Search("crisp specs", GlobalScope, 5)
	if err != nil || len(hits) != 1 {
		t.Fatalf("Search imported grok note got %+v err=%v", hits, err)
	}
}

func TestHarvestSkipsOldSessionsNoiseAndCapsBatch(t *testing.T) {
	eng, home, _ := newTestEngine(t)
	ctx := context.Background()

	oldFile := filepath.Join(home, ".claude", "projects", "-work-proj", "old.jsonl")
	writeLines(t, oldFile, `{"type":"user","cwd":"/work/proj","message":{"role":"user","content":"Old session"}}`)
	oldTime := time.Now().Add(-130 * time.Hour)
	if err := os.Chtimes(oldFile, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}

	slackFile := filepath.Join(home, ".grok", "sessions", url.PathEscape("/home/u/.local/state/tesseract/slack"), "s1", "chat_history.jsonl")
	writeLines(t, slackFile, `{"type":"user","content":"Slack desk noise"}`)

	recent1 := filepath.Join(home, ".claude", "projects", "-work-proj", "recent1.jsonl")
	writeLines(t, recent1, `{"type":"user","cwd":"/work/proj","message":{"role":"user","content":"Recent one"}}`)
	t1 := time.Now().Add(-2 * time.Hour)
	_ = os.Chtimes(recent1, t1, t1)

	recent2 := filepath.Join(home, ".claude", "projects", "-work-proj", "recent2.jsonl")
	writeLines(t, recent2, `{"type":"user","cwd":"/work/proj","message":{"role":"user","content":"Recent two"}}`)

	worker := &stubWorker{
		reply: func(_ string) (string, error) {
			return `{"observations":[]}`, nil
		},
	}
	eng.SetWorker(worker)

	rep, err := eng.HarvestWithOptions(ctx, HarvestOptions{MaxAgeHours: 120, MaxSessions: 1})
	if err != nil {
		t.Fatalf("HarvestWithOptions: %v", err)
	}
	if rep.SessionsScanned != 1 || rep.SessionsSkipped != 2 || worker.calls != 1 {
		t.Fatalf("unexpected report: %+v calls=%d", rep, worker.calls)
	}
	if !strings.Contains(worker.prompts[0], "Recent two") {
		t.Fatalf("expected newest session first, got prompt:\n%s", worker.prompts[0])
	}

	// Second run processes remaining recent1 and does NOT touch old/slack again.
	rep2, err := eng.HarvestWithOptions(ctx, HarvestOptions{MaxAgeHours: 120, MaxSessions: 10})
	if err != nil {
		t.Fatalf("second HarvestWithOptions: %v", err)
	}
	if rep2.SessionsScanned != 1 || rep2.SessionsSkipped != 0 || worker.calls != 2 {
		t.Fatalf("unexpected second report: %+v calls=%d", rep2, worker.calls)
	}
}

func runGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeLines(t *testing.T, path string, lines ...string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
