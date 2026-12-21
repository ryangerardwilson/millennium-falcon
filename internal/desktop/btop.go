package desktop

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const btopThemeSetting = `color_theme = "current"`

func configDir() string {
	if base := os.Getenv("XDG_CONFIG_HOME"); base != "" {
		return base
	}
	return filepath.Join(homeDir(), ".config")
}

func btopConfPath() string {
	return filepath.Join(configDir(), "btop", "btop.conf")
}

func btopThemeLinkPath() string {
	return filepath.Join(configDir(), "btop", "themes", "current.theme")
}

func btopThemeTarget() string {
	return filepath.Join(currentTheme(), "btop.theme")
}

// applyBtop ensures btop points at Omarchy's active theme ("current") and
// keeps the current.theme symlink wired to the live theme's btop.theme,
// leaving all other btop.conf settings untouched.
func applyBtop(_ Record, _ io.Writer) error {
	linkChanged, err := ensureBtopThemeLink()
	if err != nil {
		return err
	}
	confChanged, err := ensureBtopConf()
	if err != nil {
		return err
	}
	if linkChanged || confChanged {
		reloadBtop()
	}
	return nil
}

func ensureBtopThemeLink() (bool, error) {
	linkPath := btopThemeLinkPath()
	want := btopThemeTarget()
	if got, err := os.Readlink(linkPath); err == nil && got == want {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
		return false, fmt.Errorf("create btop themes dir: %w", err)
	}
	if err := os.Remove(linkPath); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("remove %s: %w", linkPath, err)
	}
	if err := os.Symlink(want, linkPath); err != nil {
		return false, fmt.Errorf("link %s: %w", linkPath, err)
	}
	return true, nil
}

func ensureBtopConf() (bool, error) {
	path := btopConfPath()
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		if err := replaceFile(path, []byte(btopThemeSetting+"\n"), 0o644); err != nil {
			return false, fmt.Errorf("write %s: %w", path, err)
		}
		return true, nil
	}
	if err != nil {
		return false, fmt.Errorf("stat %s: %w", path, err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("read %s: %w", path, err)
	}
	updated, changed := setBtopColorTheme(string(body))
	if !changed {
		return false, nil
	}
	perm := info.Mode().Perm()
	if perm == 0 {
		perm = 0o644
	}
	if err := replaceFile(path, []byte(updated), perm); err != nil {
		return false, fmt.Errorf("write %s: %w", path, err)
	}
	return true, nil
}

// setBtopColorTheme updates any active color_theme line to "current" and
// appends one when absent, preserving all other lines verbatim.
func setBtopColorTheme(text string) (string, bool) {
	lines := strings.Split(text, "\n")
	found := false
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		key, val, ok := strings.Cut(trimmed, "=")
		if !ok || strings.TrimSpace(key) != "color_theme" {
			continue
		}
		found = true
		if strings.TrimSpace(val) != `"current"` {
			lines[i] = btopThemeSetting
			changed = true
		}
	}
	if found {
		if !changed {
			return text, false
		}
		return strings.Join(lines, "\n"), true
	}
	if text == "" {
		return btopThemeSetting + "\n", true
	}
	if strings.HasSuffix(text, "\n") {
		return text + btopThemeSetting + "\n", true
	}
	return text + "\n" + btopThemeSetting + "\n", true
}

func reloadBtop() {
	cmd := exec.Command("omarchy-restart-btop")
	_ = cmd.Run()
}
