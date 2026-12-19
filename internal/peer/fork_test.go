package peer

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/ryangerardwilson/tesseract/internal/tmux"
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
	if code := ForkCommand([]string{"abc", "1"}, api, os.Stderr); code != 0 || *ran != 1 {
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
// super, a shell inside a harness Session, no tmux pane, and an address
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
		if code := ForkCommand(c.args, api, &strings.Builder{}); code == 0 {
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
