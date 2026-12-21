package peer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ryangerardwilson/tesseract/internal/snapshot"
)

func TestAgyIDFromTargetsPrefersConversationDBOverPresenceLock(t *testing.T) {
	got := agyIDFromTargets([]string{
		"/home/u/.gemini/antigravity-cli/presence/p-1.lock",
		"/home/u/.gemini/antigravity-cli/conversations/c-2.db",
	})
	if got != "c-2" {
		t.Fatalf("got %q, want c-2", got)
	}
	gotLock := agyIDFromTargets([]string{
		"/home/u/.gemini/antigravity-cli/presence/13dde610-20a2-49c3-a6f0-bd841ad97abd.lock",
	})
	if gotLock != "13dde610-20a2-49c3-a6f0-bd841ad97abd" {
		t.Fatalf("got %q, want lock uuid", gotLock)
	}
}

func TestRestartSessionsResumesAgyPaneViaPresenceFD(t *testing.T) {
	dir := t.TempDir()
	id := "13dde610-20a2-49c3-a6f0-bd841ad97abd"
	lockPath := filepath.Join(dir, ".gemini", "antigravity-cli", "presence", id+".lock")
	if err := os.MkdirAll(filepath.Dir(lockPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lockPath, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "agy.log")
	script := fmt.Sprintf("#!/bin/sh\nexec 9<>%q\nprintf 'ready\\n' >> %q\nwhile true; do sleep 1; done\n", lockPath, log)
	agyBin := filepath.Join(dir, "agy")
	if err := os.WriteFile(agyBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := privateServer(t)
	newSession(t, api, "super")
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=super:", "#{pane_id}")
	mustTmux(t, api, "respawn-pane", "-k", "-t", pane, agyBin)
	waitLog(t, log, "ready")

	out, code := cli(t, api, "restart", "sessions")
	if code != 0 {
		t.Fatalf("restart: %d %s", code, out)
	}
	if !strings.Contains(out, "super 1\trestarted") {
		t.Fatalf("output %q", out)
	}
	start := mustTmux(t, api, "display-message", "-p", "-t", pane, "#{pane_start_command}")
	if !strings.Contains(start, "agy --conversation") || !strings.Contains(start, id) {
		t.Fatalf("start command %q", start)
	}
}

func TestRestartSessionsResumesClaudePaneViaSessionFile(t *testing.T) {
	dir := t.TempDir()
	id := "c-session-9999"
	sessDir := filepath.Join(dir, ".claude", "sessions")
	if err := os.MkdirAll(sessDir, 0o755); err != nil {
		t.Fatal(err)
	}
	log := filepath.Join(dir, "claude.log")
	script := fmt.Sprintf("#!/bin/sh\nprintf '{\"sessionId\":\"%s\"}\\n' > %q/$$.json\nprintf 'ready\\n' >> %q\nwhile true; do sleep 1; done\n", id, sessDir, log)
	claudeBin := filepath.Join(dir, "claude")
	if err := os.WriteFile(claudeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := privateServer(t)
	api.Env["HOME"] = dir
	newSession(t, api, "abc")
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	mustTmux(t, api, "respawn-pane", "-k", "-t", pane, claudeBin)
	waitLog(t, log, "ready")

	out, code := cli(t, api, "restart", "sessions")
	if code != 0 {
		t.Fatalf("restart: %d %s", code, out)
	}
	if !strings.Contains(out, "abc 1\trestarted") {
		t.Fatalf("output %q", out)
	}
	start := mustTmux(t, api, "display-message", "-p", "-t", pane, "#{pane_start_command}")
	if !strings.Contains(start, "claude --resume") || !strings.Contains(start, id) {
		t.Fatalf("start command %q", start)
	}
}

func TestRestartSessionsMarksRestartedSessionSeen(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(dir, "sqlx"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(dir, "run"))
	id := "01a00000-0000-7000-8000-000000000099"
	log := filepath.Join(dir, "grok.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + log + "\"\nwhile true; do sleep 1; done\n"
	grokBin := filepath.Join(dir, "grok")
	if err := os.WriteFile(grokBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := privateServer(t)
	api.Env["HOME"] = dir
	newSession(t, api, "abc")
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	mustTmux(t, api, "respawn-pane", "-k", "-t", pane, grokBin, "--resume", id)
	waitLog(t, log, "--resume "+id)

	if _, err := snapshot.WriteRuntimeSnapshot(api, nil); err != nil {
		t.Fatalf("WriteRuntimeSnapshot: %v", err)
	}
	// Prior working poll before restart.
	now := time.Now()
	if _, err := snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Total: 1, Working: 1}}, now.Add(-time.Minute)); err != nil {
		t.Fatalf("RecordAgentActivity pre: %v", err)
	}

	out, code := cli(t, api, "restart", "sessions")
	if code != 0 || !strings.Contains(out, "abc 1\trestarted") {
		t.Fatalf("restart: %d %s", code, out)
	}

	// Detached startup spin followed by settling idle must NOT mark abc unseen.
	if _, err := snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Total: 1, Working: 1}}, now.Add(5*time.Second)); err != nil {
		t.Fatalf("RecordAgentActivity boot: %v", err)
	}
	unseen, err := snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Total: 1, Working: 0}}, now.Add(10*time.Second))
	if err != nil {
		t.Fatalf("RecordAgentActivity settle: %v", err)
	}
	if unseen["abc"] {
		t.Fatalf("restarted session abc was wrongly marked unseen")
	}

	// Once attached, subsequent detached work that settles IS unseen.
	if _, err := snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Attached: true, Total: 1}}, now.Add(20*time.Second)); err != nil {
		t.Fatalf("RecordAgentActivity attach: %v", err)
	}
	if _, err := snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Total: 1, Working: 1}}, now.Add(30*time.Second)); err != nil {
		t.Fatalf("RecordAgentActivity work: %v", err)
	}
	unseen, err = snapshot.RecordAgentActivity(dir, []snapshot.AgentActivity{{Name: "abc", Total: 1, Working: 0}}, now.Add(40*time.Second))
	if err != nil {
		t.Fatalf("RecordAgentActivity real settle: %v", err)
	}
	if !unseen["abc"] {
		t.Fatalf("expected real post-attach work to mark abc unseen")
	}
}
