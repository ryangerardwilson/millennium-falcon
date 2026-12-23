package assets

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	root "github.com/ryangerardwilson/millennium-falcon"
)

func DefaultAppDir(home string) string {
	if home == "" {
		var err error
		home, err = os.UserHomeDir()
		if err != nil || home == "" {
			home = "."
		}
	}
	return filepath.Join(home, ".tesseract", "app")
}

func Write(targetDir string) error {
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return err
	}
	return fs.WalkDir(root.Assets, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "." {
			return nil
		}
		target := filepath.Join(targetDir, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := root.Assets.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if strings.HasPrefix(path, "chromium/bin/") || strings.HasPrefix(path, "tmux/scripts/") {
			mode = 0o755
		}
		return os.WriteFile(target, data, mode)
	})
}

// WriteChromium materializes the embedded Chromium extension, managed policy
// templates, and ensure script into appDir/chromium, removes any retired
// companion theme directory, and installs the executable ensure script into
// binDir/tesseract-ensure-chromium.
func WriteChromium(appDir, binDir string) error {
	if err := os.RemoveAll(filepath.Join(appDir, "chromium", "extension", "theme")); err != nil {
		return err
	}
	err := fs.WalkDir(root.Assets, "chromium", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		target := filepath.Join(appDir, filepath.FromSlash(path))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := root.Assets.ReadFile(path)
		if err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if strings.HasPrefix(path, "chromium/bin/") {
			mode = 0o755
		}
		return writeIfChanged(target, data, mode)
	})
	if err != nil {
		return err
	}
	script, err := root.Assets.ReadFile("chromium/bin/tesseract-ensure-chromium")
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(binDir, "tesseract-ensure-chromium"), script, 0o755)
}

// WriteAlacritty writes the embedded personal Alacritty configuration into
// configDir/alacritty/alacritty.toml when missing or changed.
func WriteAlacritty(configDir string) error {
	data, err := root.Assets.ReadFile("alacritty/alacritty.toml")
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(configDir, "alacritty", "alacritty.toml"), data, 0o644)
}

// WriteZathura writes the embedded personal Zathura configuration into
// configDir/zathura/zathurarc when missing or changed.
func WriteZathura(configDir string) error {
	data, err := root.Assets.ReadFile("zathura/zathurarc")
	if err != nil {
		return err
	}
	return writeIfChanged(filepath.Join(configDir, "zathura", "zathurarc"), data, 0o644)
}

func writeIfChanged(path string, data []byte, mode fs.FileMode) error {
	if existing, err := os.ReadFile(path); err == nil && bytes.Equal(existing, data) {
		if info, statErr := os.Stat(path); statErr == nil && info.Mode().Perm() == mode {
			return nil
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, mode)
}

func renderPlaceholders(data []byte, indexKey, publicLauncher string) []byte {
	rendered := strings.ReplaceAll(string(data), "__TMUX_INDEX_KEY__", indexKey)
	rendered = strings.ReplaceAll(rendered, "__TM_PUBLIC_LAUNCHER__", publicLauncher)
	return []byte(rendered)
}

func RenderTmuxConfig(targetPath, indexKey, publicLauncher string) error {
	configDir := filepath.Dir(targetPath)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	for _, stale := range []string{
		filepath.Join(configDir, "tmux.conf.d"),
		filepath.Join(configDir, "scripts"),
		filepath.Join(configDir, "even-horizontal-panes"),
	} {
		if err := os.RemoveAll(stale); err != nil {
			return err
		}
	}
	return fs.WalkDir(root.Assets, "tmux", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if path == "tmux" {
			return nil
		}
		rel := strings.TrimPrefix(path, "tmux/")
		target := filepath.Join(configDir, filepath.FromSlash(rel))
		if rel == "tmux.conf" {
			target = targetPath
		}
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := root.Assets.ReadFile(path)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		mode := fs.FileMode(0o644)
		if strings.HasPrefix(rel, "scripts/") {
			mode = 0o755
		}
		return os.WriteFile(target, renderPlaceholders(data, indexKey, publicLauncher), mode)
	})
}
