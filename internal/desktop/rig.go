package desktop

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var widgetRename = map[string]string{
	"ryan.clock":     "tesseract.clock",
	"ryan.notify":    "tesseract.notify",
	"ryan.workspace": "tesseract.workspace",
	"ryan.activity":  "tesseract.activity",
	"ryan.meters":    "tesseract.meters",
	"ryan.bluetooth": "tesseract.bluetooth",
	"ryan.network":   "tesseract.network",
}

func homeDir() string {
	return os.Getenv("HOME")
}

func rigRoot() string {
	return filepath.Join(homeDir(), ".tesseract", "rig")
}

func pluginStore() string {
	return filepath.Join(homeDir(), ".tesseract", "plugins")
}

func pluginListPath() string {
	return filepath.Join(homeDir(), ".tesseract", "config", "plugins.json")
}

func productOmarchyDir() string {
	if dir := os.Getenv("TESSERACT_OMARCHY_DIR"); dir != "" {
		return dir
	}
	return filepath.Join(homeDir(), ".tesseract", "app", "omarchy")
}

func snapshotRig(out io.Writer) error {
	home := homeDir()
	if err := copyTree(filepath.Join(home, ".config", "hypr"), filepath.Join(rigRoot(), "hypr"), home, true); err != nil {
		return err
	}
	shellPath := filepath.Join(home, ".config", "omarchy", "shell.json")
	body, err := os.ReadFile(shellPath)
	if err != nil {
		return fmt.Errorf("read shell.json: %w", err)
	}
	rewritten, plugins, err := rewriteShell(body, home)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(rigRoot(), "omarchy", "shell.json"), rewritten); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(pluginListPath()), 0o700); err != nil {
		return err
	}
	list, err := json.MarshalIndent(plugins, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFile(pluginListPath(), append(list, '\n')); err != nil {
		return err
	}
	fmt.Fprintln(out, "the desktop rig is saved in ~/.tesseract/rig")
	return nil
}

func rewriteShell(body []byte, home string) ([]byte, []string, error) {
	var doc map[string]any
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, nil, fmt.Errorf("shell.json: %w", err)
	}
	renameValue(doc)
	stripClockClick(doc)
	plugins := personalPlugins(doc)
	for _, id := range plugins {
		src := filepath.Join(home, ".config", "omarchy", "plugins", id)
		if err := copyTree(src, filepath.Join(pluginStore(), id), home, false); err != nil {
			return nil, nil, err
		}
	}
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return append(out, '\n'), plugins, nil
}

func renameValue(value any) {
	switch node := value.(type) {
	case map[string]any:
		if id, ok := node["id"].(string); ok {
			if next, found := widgetRename[id]; found {
				node["id"] = next
			}
		}
		if anchor, ok := node["centerAnchor"].(string); ok {
			if next, found := widgetRename[anchor]; found {
				node["centerAnchor"] = next
			}
		}
		for _, child := range node {
			renameValue(child)
		}
	case []any:
		for i, child := range node {
			if id, ok := child.(string); ok {
				if next, found := widgetRename[id]; found {
					node[i] = next
				}
				continue
			}
			renameValue(child)
		}
	}
}

func stripClockClick(doc map[string]any) {
	bar, _ := doc["bar"].(map[string]any)
	layout, _ := bar["layout"].(map[string]any)
	for _, slot := range layout {
		items, _ := slot.([]any)
		for _, item := range items {
			entry, _ := item.(map[string]any)
			if entry["id"] == "tesseract.clock" {
				delete(entry, "click")
			}
		}
	}
}

func expandRigShell(raw []byte, home string) ([]byte, error) {
	expanded := strings.ReplaceAll(string(raw), "@HOME@", home)
	var doc map[string]any
	if err := json.Unmarshal([]byte(expanded), &doc); err != nil {
		return nil, fmt.Errorf("shell.json: %w", err)
	}
	stripClockClick(doc)
	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

func personalPlugins(doc map[string]any) []string {
	raw, _ := doc["plugins"].([]any)
	var ids []string
	for _, item := range raw {
		entry, _ := item.(map[string]any)
		id, _ := entry["id"].(string)
		if id == "" || strings.HasPrefix(id, "tesseract.") || id == "piano-scales" || id == "alto-singer" {
			continue
		}
		ids = append(ids, id)
	}
	return ids
}

func hyprEntryHasGuard() bool {
	body, err := os.ReadFile(filepath.Join(hyprDir(), "hyprland.lua"))
	return err == nil && hasGuard(string(body))
}

func applyRig(out io.Writer, errOut io.Writer) error {
	if _, err := os.Stat(filepath.Join(rigRoot(), "omarchy", "shell.json")); err != nil {
		return fmt.Errorf("no desktop rig in ~/.tesseract/rig; run tesseract snapshot rig")
	}
	home := homeDir()
	hyprChanged, err := copyTreeChanged(filepath.Join(rigRoot(), "hypr"), filepath.Join(home, ".config", "hypr"), "@HOME@", false)
	if err != nil {
		return err
	}
	shell, err := os.ReadFile(filepath.Join(rigRoot(), "omarchy", "shell.json"))
	if err != nil {
		return err
	}
	expanded, err := expandRigShell(shell, home)
	if err != nil {
		return err
	}
	if err := writeFile(filepath.Join(home, ".config", "omarchy", "shell.json"), expanded); err != nil {
		return err
	}
	if err := installProduct(home); err != nil {
		return err
	}
	if err := installRigPlugins(home); err != nil {
		return err
	}
	hadGuard := hyprEntryHasGuard()
	if err := applyDesktop(out, errOut); err != nil {
		return err
	}
	if hyprChanged && hadGuard {
		problems, err := reloadHyprland(errOut)
		if err != nil {
			return fmt.Errorf("hyprland reload: %w", err)
		}
		if problems != "" {
			return fmt.Errorf("hyprland reports config errors after rig apply:\n%s", problems)
		}
	}
	reloadShell()
	fmt.Fprintln(out, "the desktop matches the rig")
	return nil
}

func installProduct(home string) error {
	src := productOmarchyDir()
	if err := copyTree(filepath.Join(src, "plugins"), filepath.Join(home, ".config", "omarchy", "plugins"), "", false); err != nil {
		return fmt.Errorf("product widgets: %w", err)
	}
	return copyTree(filepath.Join(src, "bar", "modules"), filepath.Join(home, ".config", "omarchy", "bar", "modules"), "", false)
}

func installRigPlugins(home string) error {
	body, err := os.ReadFile(pluginListPath())
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	var ids []string
	if err := json.Unmarshal(body, &ids); err != nil {
		return fmt.Errorf("plugins.json: %w", err)
	}
	for _, id := range ids {
		src := filepath.Join(pluginStore(), id)
		dst := filepath.Join(home, ".config", "omarchy", "plugins", id)
		if err := copyTree(src, dst, "", false); err != nil {
			return err
		}
	}
	return nil
}

func reloadShell() {
	// reloadConfig leaves a newly named QML module unloaded. A shell restart
	// builds the slot again, which is what puts the rig widgets on the bar.
	cmd := exec.Command("omarchy-restart-shell")
	_ = cmd.Run()
}

func copyTree(src, dst, home string, toRig bool) error {
	_, err := copyTreeChanged(src, dst, home, toRig)
	return err
}

func copyTreeChanged(src, dst, home string, toRig bool) (bool, error) {
	changed := false
	err := filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.Contains(info.Name(), ".bak") {
			if info.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if info.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(body)
		if toRig && home != "" {
			text = strings.ReplaceAll(text, home, "@HOME@")
		}
		if !toRig && home == "@HOME@" {
			text = strings.ReplaceAll(text, "@HOME@", homeDir())
		}
		mode := info.Mode() & 0o777
		if mode == 0 {
			mode = 0o644
		}
		data := []byte(text)
		if sameThemeFile(target, data, mode) {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		changed = true
		return os.WriteFile(target, data, mode)
	})
	return changed, err
}

func writeFile(path string, body []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, body, 0o644)
}
