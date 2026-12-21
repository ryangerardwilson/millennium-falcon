package peer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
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
