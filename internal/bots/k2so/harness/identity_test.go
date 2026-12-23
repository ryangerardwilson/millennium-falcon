package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

// whoami prints the Session, its peer, and the peer's live address.
func TestWhoamiNamesTheSessionAndItsPeer(t *testing.T) {
	w := newWorld(t)
	s, p := w.peerSession("r2d2 1")
	out, errs, code := w.ask(s, "", "whoami")
	if want := "session " + s.ID + ", peer " + p + " at r2d2 1\n"; code != 0 || out != want {
		t.Fatalf("whoami = %q %d %s, want %q", out, code, errs, want)
	}
	if _, _, code := w.ask(s, "", "whoami", "extra"); code != 2 {
		t.Fatal("whoami took an argument")
	}
}

// A Session that started in a pane no managed session held has no peer and
// says why; once the operator manages that session, the next whoami binds
// it to the pane's peer without a restart.
func TestAPeerlessSessionBindsWhenItAsksWhoItIs(t *testing.T) {
	w := newWorld(t)
	p, _ := w.broker.Config.Profile("claude", w.home)
	s, err := w.broker.open(openSpec{Profile: p, Repo: w.repo, Pane: "%9"})
	if err != nil {
		t.Fatal(err)
	}
	out, _, _ := w.ask(s, "", "whoami")
	if !strings.HasPrefix(out, "session "+s.ID+", no peer:") || !strings.Contains(out, "pane %9") {
		t.Fatalf("whoami of a peerless Session: %q", out)
	}

	r := openTestPeer(t)
	w.desk.mu.Lock()
	w.desk.panes = map[string]string{"%9": r}
	w.desk.mu.Unlock()
	w.desk.place("r2d2 1", r)
	if out, _, _ := w.ask(s, "", "whoami"); out != "session "+s.ID+", peer "+r+" at r2d2 1\n" {
		t.Fatalf("whoami after binding: %q", out)
	}
	if n, _ := countWhere("harness_session", "id = "+q(s.ID)+" AND peer_id = "+q(r)); n != 1 || s.PeerID != r {
		t.Fatal("the Session did not record its peer")
	}
}

// The launcher prints the identity line whoami prints and gives the agent
// the harness prompt ahead of its own arguments.
func TestTheLauncherPrintsWhoAndGivesThePrompt(t *testing.T) {
	needLandlock(t)
	w := newWorld(t)
	peer := openTestPeer(t)
	w.desk.panes = map[string]string{"%7": peer}
	w.desk.place("r2d2 1", peer)
	t.Setenv("TMUX_PANE", "%7")
	script := filepath.Join(t.TempDir(), "claude")
	writeFile(t, script, "#!/bin/sh\nprintf '[%s]\\n' \"$@\"\n")
	if err := os.Chmod(script, 0o755); err != nil {
		t.Fatal(err)
	}
	w.broker.Config.Agents["claude"] = agentConfig{Binary: script}
	var out, errb bytes.Buffer
	l := Launcher{Broker: w.broker, Dir: w.repo, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := l.Launch("claude", []string{"--model", "x"}); code != 0 {
		t.Fatalf("launch: %s", errb.String())
	}
	if !strings.Contains(errb.String(), ", peer "+peer+" at r2d2 1\n") || !strings.HasPrefix(errb.String(), "session ") {
		t.Fatalf("the launcher did not print the identity line: %s", errb.String())
	}
	if want := "[--append-system-prompt]\n[" + agentPrompt + "]\n[--model]\n[x]\n[--permission-mode]\n[default]\n"; out.String() != want {
		t.Fatalf("agent argv %q, want %q", out.String(), want)
	}
	for _, fact := range []string{"reaches only your own subagents", "k2so harness whoami",
		"k2so harness land --session <id>", "do not try to lock",
		"land moves the branch the task was cut from, and leaves the checkout on its own branch",
		"k2so harness install [--session <id>]"} {
		if !strings.Contains(agentPrompt, fact) {
			t.Fatalf("the prompt lacks %q", fact)
		}
	}
	if strings.Contains(agentPrompt, "k2so harness send") || strings.Contains(agentPrompt, "k2so harness inbox") {
		t.Fatal("the prompt still tells an agent to message another peer")
	}

	errb.Reset()
	out.Reset()
	t.Setenv("TMUX_PANE", "")
	if code := l.Launch("claude", nil); code != 0 || !strings.Contains(errb.String(), ", no peer: it started outside tmux") {
		t.Fatalf("a launch outside tmux: %d %s", code, errb.String())
	}
}

// Each agent takes the prompt its own way; another binary takes it only
// through prompt_args.
func TestPromptArgsPerAgent(t *testing.T) {
	var cfg Config
	for name, flag := range map[string]string{"claude": "--append-system-prompt", "codex": "-c", "grok": "--rules"} {
		p, _ := cfg.Profile(name, "/home/x")
		if len(p.PromptArgs) == 0 || p.PromptArgs[0] != flag {
			t.Fatalf("%s prompt args %v", name, p.PromptArgs)
		}
	}
	p, _ := cfg.Profile("codex", "/home/x")
	key, value, _ := strings.Cut(withPrompt(p.PromptArgs, agentPrompt)[1], "=")
	var v map[string]string
	if _, err := toml.Decode(key+" = "+value, &v); err != nil || v["developer_instructions"] != agentPrompt {
		t.Fatalf("codex developer_instructions does not parse back: %v", err)
	}
	cfg.Agents = map[string]agentConfig{"claude": {Binary: "/bin/sh"}, "grok": {Binary: "/bin/sh", PromptArgs: []string{"--x", "{prompt}"}}}
	if p, _ := cfg.Profile("claude", "/home/x"); p.PromptArgs != nil {
		t.Fatalf("another binary got the claude flags: %v", p.PromptArgs)
	}
	if p, _ := cfg.Profile("grok", "/home/x"); strings.Join(p.PromptArgs, " ") != "--x {prompt}" {
		t.Fatalf("prompt_args not used: %v", p.PromptArgs)
	}
}

// A super agent the operator starts is told what super is, and that other
// super peers may exist.
func TestASuperAgentIsToldWhatSuperIs(t *testing.T) {
	for _, fact := range []string{"Super is the operator's own agent", "Other super peers may be running"} {
		if !strings.Contains(superSessionPrompt, fact) {
			t.Fatalf("super prompt %q lacks %q", superSessionPrompt, fact)
		}
	}
}
