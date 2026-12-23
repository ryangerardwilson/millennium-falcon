package harness

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTaskScopeReloadsARepoListedAfterStart(t *testing.T) {
	home := t.TempDir()
	dir := filepath.Join(home, ".config", "k2so")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	repo := t.TempDir()
	if out, err := exec.Command("git", "init", "-q", repo).CombinedOutput(); err != nil {
		t.Fatalf("git init: %v %s", err, out)
	}
	b := &Broker{Host: Host{Home: home}, configFromDisk: true}
	if _, why := b.taskScope(repo); why == "" {
		t.Fatal("unlisted repo was in scope")
	}
	body := "[[task]]\nrepo = \"" + repo + "\"\nagents = [\"grok\"]\n"
	if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, why := b.taskScope(repo); why != "" || got == "" {
		t.Fatalf("listed repo refused: %s %s", got, why)
	}
}
