package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPromptWithMemoryAppendsIndex(t *testing.T) {
	home := t.TempDir()
	storeDir := filepath.Join(home, ".local", "share", "l337", "store", "global")
	if err := os.MkdirAll(storeDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(home, ".local", "bin", "l337")
	if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\necho '# Memory Index (global)'\necho '- [Habits](global/topics/habits.md): Keep diffs small'\n"
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	b := &Broker{Host: Host{Home: home}}
	got := b.promptWithMemory("BASE", "/tmp/work")
	if !strings.HasPrefix(got, "BASE") || !strings.Contains(got, "Keep diffs small") {
		t.Fatalf("unexpected promptWithMemory output:\n%s", got)
	}

	t.Setenv("K2SO_NO_MEMORY", "1")
	if gotDisabled := b.promptWithMemory("BASE", "/tmp/work"); gotDisabled != "BASE" {
		t.Fatalf("K2SO_NO_MEMORY=1 did not suppress memory: %q", gotDisabled)
	}
}

func TestPromptWithMemoryNoStoreReturnsBase(t *testing.T) {
	b := &Broker{Host: Host{Home: t.TempDir()}}
	if got := b.promptWithMemory("BASE", "/tmp/work"); got != "BASE" {
		t.Fatalf("expected BASE unchanged, got %q", got)
	}
}
