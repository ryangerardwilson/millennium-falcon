package peer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRestartSessionsResumesAGrokPaneAndLeavesShells(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "grok.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + log + "\"\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(filepath.Join(dir, "grok"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := privateServer(t)
	newSession(t, api, "abc")
	newSession(t, api, "xyz")
	id := "01a00000-0000-7000-8000-000000000001"
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	mustTmux(t, api, "respawn-pane", "-k", "-t", pane, filepath.Join(dir, "grok"), "--resume", id)
	waitLog(t, log, "--resume "+id)
	shell := mustTmux(t, api, "display-message", "-p", "-t", "=xyz:", "#{pane_id}")
	before := mustTmux(t, api, "display-message", "-p", "-t", shell, "#{pane_pid}")
	out, code := cli(t, api, "restart", "sessions")
	if code != 0 {
		t.Fatalf("restart: %d %s", code, out)
	}
	if !strings.Contains(out, "abc 1\trestarted") {
		t.Fatalf("output %q", out)
	}
	start := mustTmux(t, api, "display-message", "-p", "-t", pane, "#{pane_start_command}")
	if !strings.Contains(start, "grok --resume") || !strings.Contains(start, id) {
		t.Fatalf("start command %q", start)
	}
	if got := mustTmux(t, api, "display-message", "-p", "-t", shell, "#{pane_pid}"); got != before {
		t.Fatalf("shell pane restarted: %s -> %s", before, got)
	}
}

func TestRestartSessionsSkipsTheCallerPane(t *testing.T) {
	dir := t.TempDir()
	log := filepath.Join(dir, "grok.log")
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"" + log + "\"\nwhile true; do sleep 1; done\n"
	if err := os.WriteFile(filepath.Join(dir, "grok"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := privateServer(t)
	newSession(t, api, "abc")
	id := "01a00000-0000-7000-8000-000000000002"
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	mustTmux(t, api, "respawn-pane", "-k", "-t", pane, filepath.Join(dir, "grok"), "--resume", id)
	waitLog(t, log, "--resume "+id)
	before := mustTmux(t, api, "display-message", "-p", "-t", pane, "#{pane_pid}")
	api.Env["TMUX_PANE"] = pane
	out, code := cli(t, api, "restart", "sessions")
	if code != 0 || !strings.Contains(out, "abc 1\tskipped: this pane") {
		t.Fatalf("restart: %d %s", code, out)
	}
	if got := mustTmux(t, api, "display-message", "-p", "-t", pane, "#{pane_pid}"); got != before {
		t.Fatalf("caller pane restarted: %s -> %s", before, got)
	}
}

func waitLog(t *testing.T, path, want string) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if strings.Contains(readTestFile(path), want) {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("%s missing %q", path, want)
}

func readTestFile(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(b)
}
