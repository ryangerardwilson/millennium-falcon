package harness

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/sqlxdb"
)

// An agent the operator starts in the super session is still a Session:
// c3po records it, with the super pane's peer, and its broker answers its
// peer commands. It is not confined. It has no worktree, scratch, or build
// directory of its own and runs where the operator started it, with the
// operator's environment, and the harness guarantees nothing about what it
// does.

// superPeerOps are the broker operations a super-session agent's broker
// serves: who it is. Writes, git, gh, children, and requests it does
// itself, without the broker.
var superPeerOps = map[string]bool{"whoami": true, "gmail": true}

// superSessionPrompt is what a super-session agent is told at start.
const superSessionPrompt = "You are the operator's own agent in the super session: the operator started you in a super pane. " +
	"You run outside the k2so harness sandbox with the operator's privileges: the filesystem, the network, the clipboard, " +
	"credentials, and Wayland. You write files and run git and gh yourself; no broker stands between you and them, and the " +
	"harness guarantees nothing about what you do. The harness records this Session and its peer: `k2so harness whoami` " +
	"prints who you are. A claude, codex, or grok you start here is super too: unconfined and recorded. " + superFacts

// superFacts is what every super agent is told about super.
const superFacts = "Super is the operator's own agent: it runs in a pane of the permanent super session, outside the harness sandbox, " +
	"and only the operator starts it, by typing claude, codex, or grok in a super pane. " +
	"Other super peers may be running in the other panes of the super session."

// launchSuper runs agent in the super pane pane: it gives the pane its super
// peer when it has none, opens a super Session for it, or a child of the
// super Session already running in that pane, keeps the broker listening
// for its peer commands, runs the agent unconfined in the operator's
// directory, and closes the Session when it exits. The exit status is the
// agent's.
func (l Launcher) launchSuper(agent string, args []string, pane string) int {
	b := l.Broker
	args, _ = stripAllowKernelGaps(args)
	p, ok := b.Config.Profile(agent, b.Host.Home)
	if !ok {
		fmt.Fprintf(l.Stderr, "c3po: unknown agent %q\n", agent)
		return 2
	}
	peer, err := b.superPeer(pane)
	if err != nil {
		fmt.Fprintln(l.Stderr, "c3po: super:", err)
		return 1
	}
	s, err := b.openSuper(p, l.Dir, pane, peer, l.Stderr)
	if err != nil {
		fmt.Fprintln(l.Stderr, "c3po: super session:", err)
		return 1
	}
	fmt.Fprintln(l.Stderr, b.identity(s, ""), "(super, unconfined)")
	code := 1
	if err := b.listen(s); err != nil {
		fmt.Fprintln(l.Stderr, "c3po: broker:", err)
	} else if err := l.prepareIn(l.Dir); err != nil {
		fmt.Fprintln(l.Stderr, "c3po: fork:", err)
	} else {
		code = b.runUnconfined(s, l.Dir, args, l.Stdin, l.Stdout, l.Stderr)
	}
	b.stop(s)
	if err := endSession(s); err != nil {
		fmt.Fprintln(l.Stderr, "c3po: close:", err)
	}
	return code
}

// superPeer is the super peer stamped on pane, stamped now when it has none.
func (b *Broker) superPeer(pane string) (string, error) {
	peer, err := b.desk().PaneOwner(pane)
	if err != nil || peer == "" {
		if peer, err = b.desk().StampPane(pane); err != nil {
			return "", fmt.Errorf("pane %s has no peer and tesseract could not stamp one: %w", pane, err)
		}
	}
	n, err := countWhere("harness_peer", "id = "+q(peer)+" AND kind = 'super' AND closed_at IS NULL")
	if err != nil {
		return "", err
	}
	if n == 0 {
		return "", fmt.Errorf("pane %s is peer %s, which c3po has no open super record of; the operator checks k2so harness peer list", pane, peer)
	}
	return peer, nil
}

// openSuper records a super Session for the agent profile p started in dir.
// When the peer already runs a super Session whose broker answers, this
// one is that Session's child, in its Task and acting for its peer, since
// a peer has one open top-level Session; otherwise it is top-level and
// names the peer. Its worktree column names a directory that is never
// made, so nothing sweeps, reconciles, or watches it.
func (b *Broker) openSuper(p Profile, dir, pane, peer string, stderr io.Writer) (*Session, error) {
	live, err := b.liveSessionOf(peer, "", stderr)
	if err != nil {
		return nil, err
	}
	id := newID()
	repo := dir
	if root, err := repoRoot(dir); err == nil {
		repo = root
	}
	home := filepath.Join(b.Root, "sessions", id)
	s := &Session{ID: id, Agent: p.Name, Repo: repo, Worktree: filepath.Join(home, "super"), Scratch: home, Build: home,
		Pane: pane, PeerID: peer, Socket: filepath.Join(b.Sockets, id, "broker.sock"), Unconfined: true, profile: p}
	if live != "" {
		parent, err := b.fullSession(live)
		if err != nil {
			return nil, err
		}
		s.ParentID, s.TaskID, s.Depth, s.PeerID = parent.ID, parent.TaskID, parent.Depth+1, ""
	} else {
		s.TaskID = newID()
		if err := insertTask(s.TaskID, s.Repo, "", ""); err != nil {
			return nil, err
		}
	}
	if err := os.MkdirAll(filepath.Dir(s.Socket), 0o700); err != nil {
		return nil, err
	}
	return s, insertSession(s)
}

// liveSessionOf is the open Session of peer, other than self, whose broker
// answers, or "". An open Session whose broker no longer answers is closed
// as abandoned, with its Leases and Task.
func (b *Broker) liveSessionOf(peer, self string, stderr io.Writer) (string, error) {
	var rows []struct {
		ID     string `json:"id"`
		TaskID string `json:"task_id"`
	}
	if err := sqlxdb.Query("SELECT id, task_id FROM harness_session WHERE peer_id = "+q(peer)+" AND ended_at IS NULL AND id <> "+q(self), &rows); err != nil {
		return "", err
	}
	for _, r := range rows {
		if answers(filepath.Join(b.Sockets, r.ID, "broker.sock")) {
			return r.ID, nil
		}
		t := now()
		if err := sqlxdb.Exec(fmt.Sprintf("UPDATE harness_session SET ended_at = %d WHERE id = %s;\n"+
			"UPDATE harness_lease SET released_at = %d WHERE session_id = %s AND released_at IS NULL;\n"+
			"UPDATE harness_task SET ended_at = %d, status = 'abandoned' WHERE id = %s AND ended_at IS NULL",
			t, q(r.ID), t, q(r.ID), t, q(r.TaskID))); err != nil {
			return "", err
		}
		fmt.Fprintf(stderr, "c3po: session %s of peer %s had no broker; it is closed as abandoned\n", r.ID, peer)
	}
	return "", nil
}

// runUnconfined runs the super Session's agent in dir with the operator's
// environment, its account selected, and the broker that answers its peer
// commands named, and returns its exit status. Nothing is stripped and no
// sandbox is entered.
func (b *Broker) runUnconfined(s *Session, dir string, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	env := setEnv(operatorEnv(withAccount(s.profile.Name, b.Env)), brokerwire.SuperSocketEnv, s.Socket)
	bin, err := agentBinary(s.profile.Binary, envValue(env, "PATH"))
	if err != nil {
		fmt.Fprintln(stderr, "c3po:", err)
		return 127
	}
	_ = b.trustAgentFolders(s.profile.Name, []string{dir})
	agentArgs := agentTrustArgs(s.profile, b.Host.Home, []string{dir}, args)
	cmd := exec.Command(bin, append(withPrompt(s.profile.PromptArgs, b.promptWithMemory(superSessionPrompt, dir)), agentArgs...)...)
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	return runForeground(cmd, stderr)
}

// refuseSuperOp refuses a broker operation a super-session agent does
// itself.
func refuseSuperOp(s *Session, op string, stderr io.Writer) int {
	fmt.Fprintf(stderr, "c3po: session %s is the operator's super agent, outside the sandbox; it does %s itself, and its broker answers only whoami\n", s.ID, op)
	return 2
}
