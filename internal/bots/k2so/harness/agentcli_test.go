package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const fakeAgentCLI = `#!/bin/sh
echo "broker=${C3PO_BROKER:-none} session=${C3PO_SESSION:-none} dbus=${DBUS_SESSION_BUS_ADDRESS:-none}"
echo "args=$*"
echo "stdin=$(cat)"
`

func agentCLIWorld(t *testing.T, name string) *world {
	t.Helper()
	w := newWorld(t)
	bin := t.TempDir()
	writeFile(t, filepath.Join(bin, name), fakeAgentCLI)
	if err := os.Chmod(filepath.Join(bin, name), 0o755); err != nil {
		t.Fatal(err)
	}
	setBrokerPath(w, bin+":"+envValue(w.broker.Env, "PATH"))
	return w
}

func TestSessionRunsAntigravityThroughTheBroker(t *testing.T) {
	needLandlock(t)
	w := agentCLIWorld(t, "agy")
	s := w.session()
	out, code := w.inside(s, s.Worktree, "agy", "--print", "hello")
	if code != 0 {
		t.Fatalf("agy exited %d: %s", code, out)
	}
	for _, part := range []string{"broker=none", "session=none", "args=--print hello"} {
		if !strings.Contains(out, part) {
			t.Fatalf("agy output missing %q: %s", part, out)
		}
	}
	if strings.Contains(out, "broker="+s.Socket) {
		t.Fatalf("agy ran inside the Session: %s", out)
	}
}

func TestHeadlessClaudeRunsThroughTheBroker(t *testing.T) {
	needLandlock(t)
	w := agentCLIWorld(t, "claude")
	s := w.session()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	// The Session's claude shim runs k2so claude. A print start must reach
	// the broker instead of opening a confined child.
	out, code := w.inside(s, s.Worktree, self, "claude", "-p", "hello")
	if code != 0 {
		t.Fatalf("claude exited %d: %s", code, out)
	}
	for _, part := range []string{"broker=none", "session=none", "args=-p hello"} {
		if !strings.Contains(out, part) {
			t.Fatalf("claude output missing %q: %s", part, out)
		}
	}
}

func TestHeadlessPrintStopsAtDoubleDash(t *testing.T) {
	if !headlessPrint([]string{"-p", "hello"}) || headlessPrint([]string{"--", "-p"}) || headlessPrint([]string{"--resume", "abc"}) {
		t.Fatal("headless print detection is wrong")
	}
}
