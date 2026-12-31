package docs

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"sync/atomic"
	"testing"
	"time"
)

func TestWriteWhileEditingUploadsToNebulaImmediately(t *testing.T) {
	m := open(t)
	m.watchEvery = 15 * time.Millisecond
	put(t, "notes.md", "v1\n")
	m.reload()
	m.settle()

	var editedPath string
	m.editor = func(path string) *exec.Cmd {
		editedPath = path
		return exec.Command("true")
	}

	uploadedBeforeExit := make(chan string, 1)
	m.run = func(*exec.Cmd) error {
		// Simulate :w while vim stays open.
		if err := os.WriteFile(editedPath, []byte("v2 saved with :w\n"), 0o600); err != nil {
			return err
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if body(t, "notes.md") == "v2 saved with :w\n" {
				uploadedBeforeExit <- "v2"
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		// Simulate a second :w before quitting.
		if err := os.WriteFile(editedPath, []byte("v3 second :w\n"), 0o600); err != nil {
			return err
		}
		deadline = time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if body(t, "notes.md") == "v3 second :w\n" {
				break
			}
			time.Sleep(15 * time.Millisecond)
		}
		return nil
	}

	press(m, "enter")

	select {
	case got := <-uploadedBeforeExit:
		if got != "v2" {
			t.Fatalf("unexpected upload marker %q", got)
		}
	default:
		t.Fatal("document did not upload to nebula on :w before editor exited")
	}
	if got := body(t, "notes.md"); got != "v3 second :w\n" {
		t.Fatalf("final s3 body = %q, want v3", got)
	}
	if m.status != "saved /notes.md" {
		t.Fatalf("status = %q, want saved notes.md", m.status)
	}
}

type failingThenOKStore struct {
	docStore
	fail atomic.Bool
	puts atomic.Int32
}

func (f *failingThenOKStore) put(ctx context.Context, local, key string) error {
	f.puts.Add(1)
	if f.fail.Load() {
		return errors.New("offline")
	}
	return f.docStore.put(ctx, local, key)
}

func TestWriteWhileOfflineSavesPendingAndUploadsOnExitWhenOnline(t *testing.T) {
	m := open(t)
	m.watchEvery = 15 * time.Millisecond
	put(t, "notes.md", "v1\n")
	m.reload()
	m.settle()

	st := &failingThenOKStore{docStore: m.store}
	st.fail.Store(true)
	m.store = st

	var editedPath string
	m.editor = func(path string) *exec.Cmd {
		editedPath = path
		return exec.Command("true")
	}
	m.run = func(*exec.Cmd) error {
		if err := os.WriteFile(editedPath, []byte("offline draft\n"), 0o600); err != nil {
			return err
		}
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if _, ok := m.outbox.path("notes.md"); ok && st.puts.Load() >= 1 {
				break
			}
			time.Sleep(5 * time.Millisecond)
		}
		// Should have tried once, persisted to pending, and NOT spammed puts.
		if st.puts.Load() != 1 {
			t.Errorf("expected 1 failed live put while offline, got %d", st.puts.Load())
		}
		if _, ok := m.outbox.path("notes.md"); !ok {
			t.Errorf("expected :w while offline to persist in pending outbox")
		}
		// Come back online right before :wq.
		st.fail.Store(false)
		return nil
	}

	press(m, "enter")

	if got := body(t, "notes.md"); got != "offline draft\n" {
		t.Fatalf("final s3 body = %q, want offline draft", got)
	}
	if _, ok := m.outbox.path("notes.md"); ok {
		t.Fatal("pending outbox entry was not cleared after successful upload")
	}
}
