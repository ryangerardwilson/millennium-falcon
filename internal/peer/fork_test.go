package peer

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

// recordFork makes forkExec run the fake k2so as a child and return, and
// reports how many times it ran.
func recordFork(t *testing.T) *int {
	t.Helper()
	n := 0
	saved := forkExec
	forkExec = func(bin string, argv []string, env []string) error {
		n++
		cmd := exec.Command(bin, argv[1:]...)
		cmd.Env = env
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("fake k2so: %v %s", err, out)
		}
		return nil
	}
	t.Cleanup(func() { forkExec = saved })
	return &n
}

// sessionNames is every tmux session on the private server.
func sessionNames(t *testing.T, api *tmux.API) string {
	t.Helper()
	return mustTmux(t, api, "list-sessions", "-F", "#{session_name}")
}

// From a pane of another managed session, tesseract fork abc 1 runs k2so
// fork abc 1 in its own process and makes no session.
func TestForkHandsTheAddressToC3po(t *testing.T) {
	api := privateServer(t)
	newSession(t, api, "abc")
	newSession(t, api, "xyz")
	for _, name := range []string{"abc", "xyz"} {
		if out, code := cli(t, api, "manage", "session", name); code != 0 {
			t.Fatalf("manage %s: %s", name, out)
		}
	}
	api.Env["TMUX_PANE"] = mustTmux(t, api, "display-message", "-p", "-t", "=xyz:", "#{pane_id}")
	before := sessionNames(t, api)
	ran := recordFork(t)
	var out bytes.Buffer
	if code := ForkCommand([]string{"abc", "1"}, api, &out, os.Stderr); code != 0 || *ran != 1 {
		t.Fatalf("fork: %d, k2so ran %d times", code, *ran)
	}
	if calls := fakeCalls(t, api); !strings.HasSuffix(calls, "fork abc 1\n") {
		t.Fatalf("k2so calls %q", calls)
	}
	if after := sessionNames(t, api); after != before {
		t.Fatalf("sessions %q -> %q", before, after)
	}
}

// A missing position, an extra word, a position that is not a number,
// a shell inside a harness Session, no tmux pane, and an address
// with no pane each exit non-zero, run no k2so fork, and make no session.
func TestForkRefusesWithoutAnAddress(t *testing.T) {
	api := privateServer(t)
	newSession(t, api, "abc")
	if out, code := cli(t, api, "manage", "session", "abc"); code != 0 {
		t.Fatalf("manage: %s", out)
	}
	pane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	before := sessionNames(t, api)
	ran := recordFork(t)
	for _, c := range []struct {
		args []string
		env  map[string]string
	}{
		{[]string{"abc"}, map[string]string{"TMUX_PANE": pane}},
		{[]string{"abc", "1", "2"}, map[string]string{"TMUX_PANE": pane}},
		{[]string{"abc", "one"}, map[string]string{"TMUX_PANE": pane}},
		{[]string{"super", "1"}, map[string]string{"TMUX_PANE": pane}},
		{[]string{"abc", "1"}, map[string]string{"TMUX_PANE": pane, "C3PO_SESSION": "s1"}},
		{[]string{"abc", "1"}, map[string]string{"TMUX_PANE": ""}},
		{[]string{"abc", "1"}, map[string]string{"TMUX_PANE": "%999"}},
		{[]string{"abc", "2"}, map[string]string{"TMUX_PANE": pane}},
	} {
		for k, v := range c.env {
			api.Env[k] = v
		}
		if code := ForkCommand(c.args, api, &bytes.Buffer{}, &strings.Builder{}); code == 0 {
			t.Fatalf("%v %v was not refused", c.args, c.env)
		}
		delete(api.Env, "C3PO_SESSION")
	}
	if *ran != 0 || strings.Contains(fakeCalls(t, api), "fork") {
		t.Fatalf("k2so fork ran: %d %q", *ran, fakeCalls(t, api))
	}
	if after := sessionNames(t, api); after != before {
		t.Fatalf("sessions %q -> %q", before, after)
	}
}

func TestForkNamedAgentTakesThisPane(t *testing.T) {
	api := privateServer(t)
	mustTmux(t, api, "set-environment", "-g", "FAKE_K2SO", api.Env["FAKE_K2SO"])
	newSession(t, api, "abc")
	newSession(t, api, "xyz")
	for _, name := range []string{"abc", "xyz"} {
		if out, code := cli(t, api, "manage", "session", name); code != 0 {
			t.Fatalf("manage %s: %s", name, out)
		}
	}
	beforeRow, err := row(api, "abc")
	if err != nil || len(beforeRow) != 1 {
		t.Fatalf("before row: %+v %v", beforeRow, err)
	}
	sourcePane := beforeRow[0].ID
	sourcePID := mustTmux(t, api, "display-message", "-p", "-t", sourcePane, "#{pane_pid}")
	api.Env["TMUX_PANE"] = mustTmux(t, api, "display-message", "-p", "-t", "=xyz:", "#{pane_id}")
	beforeSessions := sessionNames(t, api)
	ran := recordFork(t)

	var out, errOut bytes.Buffer
	if code := ForkCommand([]string{"abc", "1", "agy"}, api, &out, &errOut); code != 0 || *ran != 1 {
		t.Fatalf("fork abc 1 agy exited %d (ran %d): out=%q err=%q", code, *ran, out.String(), errOut.String())
	}
	if strings.TrimSpace(out.String()) != "" {
		t.Fatalf("fork printed %q", out.String())
	}
	abcRow, err := row(api, "abc")
	if err != nil || len(abcRow) != 1 || abcRow[0].ID != sourcePane {
		t.Fatalf("abc row: %+v %v", abcRow, err)
	}
	if pid := mustTmux(t, api, "display-message", "-p", "-t", sourcePane, "#{pane_pid}"); pid != sourcePID {
		t.Fatalf("source pane process changed: %s -> %s", sourcePID, pid)
	}
	if xyzRow, _ := row(api, "xyz"); len(xyzRow) != 1 {
		t.Fatalf("xyz pane count changed: %d", len(xyzRow))
	}
	if afterSessions := sessionNames(t, api); afterSessions != beforeSessions {
		t.Fatalf("sessions changed: %q -> %q", beforeSessions, afterSessions)
	}
	calls := fakeCalls(t, api)
	if !strings.Contains(calls, "fork --check abc 1 agy\n") || !strings.Contains(calls, "fork abc 1 agy\n") {
		t.Fatalf("k2so calls %q", calls)
	}
}

func TestForkNamedAgentFromSuperTakesThisPane(t *testing.T) {
	api := privateServer(t)
	mustTmux(t, api, "set-environment", "-g", "FAKE_K2SO", api.Env["FAKE_K2SO"])
	if out, code := cli(t, api, "ensure", "super"); code != 0 {
		t.Fatalf("ensure super: %s", out)
	}
	before, err := row(api, "super")
	if err != nil || len(before) != 1 {
		t.Fatalf("super row: %+v %v", before, err)
	}
	sourcePID := mustTmux(t, api, "display-message", "-p", "-t", before[0].ID, "#{pane_pid}")
	newSession(t, api, "abc")
	if out, code := cli(t, api, "manage", "session", "abc"); code != 0 {
		t.Fatalf("manage abc: %s", out)
	}
	api.Env["TMUX_PANE"] = mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	ran := recordFork(t)
	var out, errOut bytes.Buffer
	if code := ForkCommand([]string{"super", "1", "agy"}, api, &out, &errOut); code != 0 || *ran != 1 {
		t.Fatalf("fork super 1 agy exited %d (ran %d): out=%q err=%q", code, *ran, out.String(), errOut.String())
	}
	if strings.TrimSpace(out.String()) != "" {
		t.Fatalf("fork printed %q", out.String())
	}
	after, err := row(api, "super")
	if err != nil || len(after) != 1 || after[0].ID != before[0].ID {
		t.Fatalf("super row after fork: %+v %v", after, err)
	}
	if pid := mustTmux(t, api, "display-message", "-p", "-t", before[0].ID, "#{pane_pid}"); pid != sourcePID {
		t.Fatalf("super pane process changed: %s -> %s", sourcePID, pid)
	}
	calls := fakeCalls(t, api)
	if !strings.Contains(calls, "fork --check super 1 agy\n") || !strings.Contains(calls, "fork super 1 agy\n") {
		t.Fatalf("k2so calls %q", calls)
	}
}

func TestForkNamedAgentRefusesInvalidCasesWithoutCreatingAnything(t *testing.T) {
	api := privateServer(t)
	newSession(t, api, "abc")
	if out, code := cli(t, api, "manage", "session", "abc"); code != 0 {
		t.Fatalf("manage abc: %s", out)
	}
	if out, code := cli(t, api, "ensure", "super"); code != 0 {
		t.Fatalf("ensure super: %s", out)
	}
	abcPane := mustTmux(t, api, "display-message", "-p", "-t", "=abc:", "#{pane_id}")
	beforeSessions := sessionNames(t, api)
	beforeCalls := fakeCalls(t, api)
	ran := recordFork(t)

	for _, tc := range []struct {
		args []string
		env  map[string]string
	}{
		{[]string{"abc", "1", "bogus"}, map[string]string{"TMUX_PANE": abcPane}},
		{[]string{"abc", "1", "claude", "extra"}, map[string]string{"TMUX_PANE": abcPane}},
		{[]string{"abc", "0", "claude"}, map[string]string{"TMUX_PANE": abcPane}},
		{[]string{"abc", "one", "claude"}, map[string]string{"TMUX_PANE": abcPane}},
		{[]string{"abc", "9", "claude"}, map[string]string{"TMUX_PANE": abcPane}},
		{[]string{"abc", "1", "claude"}, map[string]string{"TMUX_PANE": abcPane, "C3PO_SESSION": "s1"}},
		{[]string{"abc", "1", "claude"}, map[string]string{"TMUX_PANE": ""}},
		{[]string{"abc", "1", "claude"}, map[string]string{"TMUX_PANE": "%999"}},
	} {
		for k, v := range tc.env {
			api.Env[k] = v
		}
		var out, errOut bytes.Buffer
		if code := ForkCommand(tc.args, api, &out, &errOut); code == 0 {
			t.Fatalf("case %v %v was not refused", tc.args, tc.env)
		}
		delete(api.Env, "C3PO_SESSION")
	}
	if calls := fakeCalls(t, api); calls != beforeCalls {
		t.Fatalf("k2so was called on pre-check refusals: %q", strings.TrimPrefix(calls, beforeCalls))
	}

	// Make k2so fork --check fail (no live conversation) and verify nothing is created.
	if err := os.WriteFile(filepath.Join(api.Env["FAKE_K2SO"], "fail.fork---check-abc-1"), []byte("no live conversation\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	api.Env["TMUX_PANE"] = abcPane
	var out, errOut bytes.Buffer
	if code := ForkCommand([]string{"abc", "1", "grok"}, api, &out, &errOut); code == 0 || !strings.Contains(errOut.String(), "no live conversation") {
		t.Fatalf("failed check not refused: code=%d err=%q", code, errOut.String())
	}
	if r, _ := row(api, "abc"); len(r) != 1 {
		t.Fatalf("abc gained a pane on refusal: %+v", r)
	}
	if strings.Contains(strings.TrimPrefix(fakeCalls(t, api), beforeCalls), "harness peer open") {
		t.Fatalf("opened a peer on refusal: %s", fakeCalls(t, api))
	}
	if afterSessions := sessionNames(t, api); afterSessions != beforeSessions {
		t.Fatalf("sessions changed: %q -> %q", beforeSessions, afterSessions)
	}
	if *ran != 0 {
		t.Fatalf("k2so fork exec ran %d times on refusal", *ran)
	}
}
