package tool

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureGrokSidebarOffWritesAMissingKey(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, grokConfig)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(grokConfigFixture), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EnsureGrokSidebarOff(home); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Replace(grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = false\n", 1)
	if string(got) != want {
		t.Fatalf("config.toml:\n%s\nwant:\n%s", got, want)
	}
}

func TestEnsureGrokSidebarOffLeavesAPresentKey(t *testing.T) {
	home := t.TempDir()
	path := filepath.Join(home, grokConfig)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	config := strings.Replace(grokConfigFixture, "terminal_theme = true\n", "terminal_theme = true\nsidebar = true\n", 1)
	if err := os.WriteFile(path, []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := EnsureGrokSidebarOff(home); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != config {
		t.Fatalf("config.toml changed:\n%s", got)
	}
}

func TestEnsureGrokSidebarOffLeavesAMissingFileMissing(t *testing.T) {
	home := t.TempDir()

	if err := EnsureGrokSidebarOff(home); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(home, grokConfig)); !os.IsNotExist(err) {
		t.Fatalf("missing config.toml was created: %v", err)
	}
}
