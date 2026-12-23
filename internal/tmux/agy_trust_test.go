package tmux

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestTrustAgyWorkspacePreservesKeysAndIsIdempotent(t *testing.T) {
	home := t.TempDir()
	worktree := filepath.Join(t.TempDir(), "worktree")
	if err := os.MkdirAll(worktree, 0o755); err != nil {
		t.Fatal(err)
	}
	settingsPath := filepath.Join(home, ".gemini", "antigravity-cli", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(settingsPath, []byte(`{"toolPermission":"always-proceed","trustedWorkspaces":["/home/u"]}`+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := TrustAgyWorkspace(home, worktree); err != nil {
		t.Fatal(err)
	}
	first, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(first, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["toolPermission"] != "always-proceed" {
		t.Fatalf("existing key lost: %s", first)
	}
	raw, _ := doc["trustedWorkspaces"].([]any)
	var got []string
	for _, item := range raw {
		if s, ok := item.(string); ok {
			got = append(got, s)
		}
	}
	if !slices.Equal(got, []string{"/home/u", worktree}) {
		t.Fatalf("trustedWorkspaces = %q, want [/home/u %s]", got, worktree)
	}
	if err := TrustAgyWorkspace(home, worktree); err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(settingsPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(second) != string(first) {
		t.Fatalf("idempotent call rewrote settings.json")
	}
}
