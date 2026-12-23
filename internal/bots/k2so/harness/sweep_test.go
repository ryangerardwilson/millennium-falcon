package harness

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const day = int64(24 * 60 * 60)

// endAt ends s as if at unix time t.
func endAt(t *testing.T, s *Session, at int64) {
	t.Helper()
	old := now
	now = func() int64 { return at }
	defer func() { now = old }()
	if err := endSession(s); err != nil {
		t.Fatal(err)
	}
}

// age sets path's modification time to unix time at.
func age(t *testing.T, path string, at int64) {
	t.Helper()
	if err := os.Chtimes(path, time.Unix(at, 0), time.Unix(at, 0)); err != nil {
		t.Fatal(err)
	}
}

func exists(path string) bool {
	_, err := os.Lstat(path)
	return err == nil
}

func sweepOnce(t *testing.T, b *Broker) string {
	t.Helper()
	var errb bytes.Buffer
	b.sweep(&errb)
	return errb.String()
}

// An ended Session unused for 30 days loses its worktree, through git
// worktree remove, and its directory. One whose worktree has work keeps
// the worktree and loses only scratch and build. Open, recently ended,
// recently touched, and unrecorded directories stay.
func TestTheSweepRemovesEndedSessionsUnusedFor30Days(t *testing.T) {
	w := newWorld(t)
	old, recent := now()-40*day, now()-5*day
	clean, dirty, ended, touched, open := w.session(), w.session(), w.session(), w.session(), w.session()
	writeFile(t, filepath.Join(dirty.Worktree, "wip.txt"), "unsaved\n")
	endAt(t, clean, old)
	endAt(t, dirty, old)
	endAt(t, ended, recent)
	endAt(t, touched, old)
	stray := filepath.Join(w.broker.Root, "sessions", "stray")
	writeFile(t, filepath.Join(stray, "note"), "x\n")
	for _, dir := range []string{filepath.Dir(clean.Worktree), filepath.Dir(dirty.Worktree), filepath.Dir(ended.Worktree), filepath.Dir(open.Worktree), stray} {
		age(t, dir, old)
	}
	out := sweepOnce(t, w.broker)
	if !strings.Contains(out, "removed 5 ended harness paths unused for 30 days") {
		t.Fatalf("sweep said %q", out)
	}
	if exists(filepath.Dir(clean.Worktree)) {
		t.Fatal("the clean ended Session's directory is still there")
	}
	if list, _ := git(w.repo, "worktree", "list", "--porcelain"); strings.Contains(list, clean.Worktree) {
		t.Fatalf("git still lists the removed worktree:\n%s", list)
	}
	if !exists(filepath.Join(dirty.Worktree, "wip.txt")) || exists(dirty.Scratch) || exists(dirty.Build) {
		t.Fatal("a worktree with work was removed, or its scratch and build were kept")
	}
	for _, s := range []*Session{ended, touched, open} {
		if !exists(s.Worktree) || !exists(s.Scratch) || !exists(s.Build) {
			t.Fatalf("session %s lost a directory", s.ID)
		}
	}
	if !exists(stray) {
		t.Fatal("a directory with no Session was removed")
	}
	if out := sweepOnce(t, w.broker); out != "" {
		t.Fatalf("a second sweep said %q", out)
	}
}
