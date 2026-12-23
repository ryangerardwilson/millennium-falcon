package lock

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAcquireRejectsSecondScheduler(t *testing.T) {
	path := filepath.Join(t.TempDir(), "looptab.lock")

	held, err := Acquire(path)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer held.Release()

	if _, err := Acquire(path); err == nil {
		t.Fatal("Acquire() succeeded for a second scheduler")
	} else if !strings.Contains(err.Error(), "another looptab scheduler appears active") {
		t.Fatalf("Acquire() error = %v", err)
	}
}

func TestAcquireReclaimsStaleLockFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "looptab.lock")
	stalePID := "999999999\n"
	if err := os.WriteFile(path, []byte(stalePID), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

	held, err := Acquire(path)
	if err != nil {
		t.Fatalf("Acquire() with stale lock error = %v", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if string(got) == stalePID {
		t.Fatal("Acquire() left the stale PID in the lock")
	}

	if err := held.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Release() left lock file: %v", err)
	}
}
