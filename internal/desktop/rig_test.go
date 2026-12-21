package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyRigWritesTheKeymapAndTheClock(t *testing.T) {
	env := newEnv(t)
	widgets, err := filepath.Abs(filepath.Join("..", "..", "desktop", "omarchy"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TESSERACT_OMARCHY_DIR", widgets)
	env.write(filepath.Join(env.home, ".config", "hypr", "hyprland.lua"), "require(\"hypr.bindings\")\n")
	env.write(filepath.Join(env.home, ".config", "hypr", "bindings.lua"), "o.bind(\"SUPER + C\", \"Open\", \"@HOME@/.config/hypr/open-tui-popup.sh\")\n")
	env.write(filepath.Join(env.home, ".config", "omarchy", "shell.json"), `{
  "bar": {"centerAnchor": "ryan.clock", "layout": {"center": [{"id": "ryan.clock", "format": "HH:mm", "click": "/tmp/crusade"}]}},
  "plugins": [{"id": "ryan.notify"}, {"id": "genie-metrics"}]
}`)
	env.write(filepath.Join(env.home, ".config", "omarchy", "plugins", "genie-metrics", "manifest.json"), "{\"id\":\"genie-metrics\"}\n")

	if code, _, errOut := env.run("snapshot", "rig"); code != 0 {
		t.Fatalf("snapshot rig: %s", errOut)
	}
	rigBind := env.read(filepath.Join(env.home, ".tesseract", "rig", "hypr", "bindings.lua"))
	if !strings.Contains(rigBind, "@HOME@/.config/hypr/open-tui-popup.sh") {
		t.Fatalf("rig bindings = %s", rigBind)
	}
	rigShell := env.read(filepath.Join(env.home, ".tesseract", "rig", "omarchy", "shell.json"))
	if strings.Contains(rigShell, `"click"`) {
		t.Fatalf("rig shell.json kept clock click = %s", rigShell)
	}
	// Even if a stale rig shell.json still holds a click key, apply rig strips it.
	env.write(filepath.Join(env.home, ".tesseract", "rig", "omarchy", "shell.json"), `{
  "bar": {"centerAnchor": "tesseract.clock", "layout": {"center": [{"id": "tesseract.clock", "format": "HH:mm", "click": "@HOME@/.config/hypr/open-tui-popup.sh crusade"}]}},
  "plugins": [{"id": "tesseract.notify"}, {"id": "genie-metrics"}]
}`)
	if code, _, errOut := env.run("apply", "rig"); code != 0 {
		t.Fatalf("apply rig: %s", errOut)
	}
	live := env.read(filepath.Join(env.home, ".config", "hypr", "bindings.lua"))
	if !strings.Contains(live, env.home+"/.config/hypr/open-tui-popup.sh") {
		t.Fatalf("live bindings = %s", live)
	}
	shell := env.read(filepath.Join(env.home, ".config", "omarchy", "shell.json"))
	if !strings.Contains(shell, "tesseract.clock") || strings.Contains(shell, "ryan.clock") || strings.Contains(shell, `"click"`) {
		t.Fatalf("shell.json = %s", shell)
	}
	if _, err := os.Stat(filepath.Join(env.home, ".config", "omarchy", "plugins", "tesseract.clock", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	qml := env.read(filepath.Join(env.home, ".config", "omarchy", "plugins", "tesseract.clock", "BarWidget.qml"))
	if strings.Contains(qml, `root.setting("click"`) {
		t.Fatalf("BarWidget.qml still runs click setting on press")
	}
	if !strings.Contains(qml, "root.cycleFormat()") || !strings.Contains(qml, "omarchy-menu-timezone") {
		t.Fatalf("BarWidget.qml dropped right/middle click handlers")
	}
	if _, err := os.Stat(filepath.Join(env.home, ".config", "omarchy", "plugins", "genie-metrics", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if got := env.log("omarchy-restart-shell"); len(got) != 1 || got[0] != "restart" {
		t.Fatalf("shell restart = %q", got)
	}
}

func TestApplyRigReloadsHyprlandWhenGuardedHyprFileChanges(t *testing.T) {
	env := newEnv(t)
	widgets, err := filepath.Abs(filepath.Join("..", "..", "desktop", "omarchy"))
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TESSERACT_OMARCHY_DIR", widgets)
	env.write(filepath.Join(env.home, ".config", "hypr", "hyprland.lua"), entryLua+guardLine+"\n")
	env.write(filepath.Join(env.home, ".tesseract", "rig", "hypr", "hyprland.lua"), entryLua+"-- updated\n"+guardLine+"\n")
	env.write(filepath.Join(env.home, ".tesseract", "rig", "omarchy", "shell.json"), `{"bar":{"layout":{"center":[{"id":"tesseract.clock","format":"HH:mm"}]}}}`)

	env.mustRun("apply", "rig")

	if n := env.count("omarchy", "1|restart hyprctl"); n != 1 {
		t.Fatalf("reloaded hyprland %d times, want 1: %q", n, env.log("omarchy"))
	}
	if n := env.count("hyprctl", "1|configerrors"); n != 1 {
		t.Fatalf("configerrors ran %d times, want 1: %q", n, env.log("hyprctl"))
	}

	// Second run with no hypr changes does not reload Hyprland again.
	os.Remove(filepath.Join(env.stub, "omarchy.log"))
	env.mustRun("apply", "rig")
	if n := env.count("omarchy", "1|restart hyprctl"); n != 0 {
		t.Fatalf("reloaded hyprland with no changes: %q", env.log("omarchy"))
	}
}
