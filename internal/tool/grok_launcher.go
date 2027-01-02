package tool

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const grokDispatcherScript = `#!/bin/bash
# Managed by tesseract: select the Omarchy Grok account, then exec the Grok Build CLI.
if [[ -z ${GROK_HOME:-} ]] && command -v omarchy-agent-account-home >/dev/null 2>&1; then
  account_home=$(omarchy-agent-account-home grok)
  export OMARCHY_AGENT_GROK_HOME="$account_home"
  if [[ -n $account_home ]]; then
    export GROK_HOME="$account_home"
  fi
fi
exec "$HOME/.grok/bin/grok" "$@"
`

func systemGrokBinary() string {
	if override := strings.TrimSpace(os.Getenv("MF_SYSTEM_GROK_BIN")); override != "" {
		return override
	}
	return "/usr/bin/grok"
}

func hasExecutable(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir() && info.Mode()&0o111 != 0
}

// EnsureGrokLauncher defers to Omarchy's packaged grok-cli (/usr/bin/grok)
// whenever installed, retiring any stale ~/.local/bin/grok symlink or legacy
// tesseract dispatcher that points into ~/.grok/bin/.
//
// Only when /usr/bin/grok is absent does it fall back to ~/.grok/bin/grok.
func EnsureGrokLauncher(home string) error {
	linkPath := filepath.Join(home, ".local", "bin", "grok")
	dispatcher := filepath.Join(home, ".local", "state", "omarchy", "agent-accounts", "bin", "grok")
	if hasExecutable(systemGrokBinary()) {
		retireLegacyGrokOverrides(home, linkPath, dispatcher)
		return nil
	}
	target := filepath.Join(home, ".grok", "bin", "grok")
	info, err := os.Stat(target)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", target, err)
	}
	if info.IsDir() {
		return nil
	}
	if err := ensureGrokSymlink(linkPath, target); err != nil {
		return err
	}
	return ensureExecutableScript(dispatcher, []byte(grokDispatcherScript))
}

func retireLegacyGrokOverrides(home, linkPath, dispatcher string) {
	if got, err := os.Readlink(linkPath); err == nil {
		legacyPrefix := filepath.Join(home, ".grok", "bin") + string(filepath.Separator)
		if strings.HasPrefix(got, legacyPrefix) {
			_ = os.Remove(linkPath)
		}
	}
	if data, err := os.ReadFile(dispatcher); err == nil {
		body := string(data)
		if strings.Contains(body, "# Managed by tesseract:") && strings.Contains(body, `$HOME/.grok/bin/grok`) {
			_ = os.Remove(dispatcher)
		}
	}
}

func ensureGrokSymlink(linkPath, target string) error {
	if got, err := os.Readlink(linkPath); err == nil && got == target {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(linkPath), err)
	}
	if err := os.Remove(linkPath); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("remove %s: %w", linkPath, err)
	}
	if err := os.Symlink(target, linkPath); err != nil {
		return fmt.Errorf("link %s -> %s: %w", linkPath, target, err)
	}
	return nil
}

func ensureExecutableScript(path string, body []byte) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, body) {
		if info, statErr := os.Stat(path); statErr == nil && info.Mode().Perm() == 0o755 {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(path), err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".tesseract-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Chmod(0o755); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
