package tmux

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// TrustAgyWorkspace records dir (and its symlink target) in Antigravity CLI's
// ~/.gemini/antigravity-cli/settings.json trustedWorkspaces array, preserving
// all existing keys, so restoring or restarting an agy pane does not stall on
// the interactive workspace trust prompt.
func TrustAgyWorkspace(home, dir string) error {
	if home == "" || dir == "" || !filepath.IsAbs(dir) {
		return nil
	}
	paths := []string{filepath.Clean(dir)}
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		real = filepath.Clean(real)
		if filepath.IsAbs(real) && real != paths[0] {
			paths = append(paths, real)
		}
	}
	settingsPath := filepath.Join(home, ".gemini", "antigravity-cli", "settings.json")
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o700); err != nil {
		return err
	}
	root := map[string]any{}
	body, err := os.ReadFile(settingsPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &root); err != nil {
			return err
		}
	}
	existing, _ := root["trustedWorkspaces"].([]any)
	seen := map[string]bool{}
	for _, item := range existing {
		if s, ok := item.(string); ok {
			seen[filepath.Clean(s)] = true
		}
	}
	changed := false
	for _, p := range paths {
		if !seen[p] {
			existing = append(existing, p)
			seen[p] = true
			changed = true
		}
	}
	if !changed {
		return nil
	}
	root["trustedWorkspaces"] = existing
	next, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	next = append(next, '\n')
	tmp, err := os.CreateTemp(filepath.Dir(settingsPath), ".settings.*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	ok := false
	defer func() {
		if !ok {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(next); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, settingsPath); err != nil {
		return err
	}
	ok = true
	return nil
}
