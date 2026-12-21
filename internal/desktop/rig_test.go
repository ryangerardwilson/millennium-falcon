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
  "bar": {"centerAnchor": "ryan.clock", "layout": {"center": [{"id": "ryan.clock", "format": "HH:mm"}]}},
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
	if code, _, errOut := env.run("apply", "rig"); code != 0 {
		t.Fatalf("apply rig: %s", errOut)
	}
	live := env.read(filepath.Join(env.home, ".config", "hypr", "bindings.lua"))
	if !strings.Contains(live, env.home+"/.config/hypr/open-tui-popup.sh") {
		t.Fatalf("live bindings = %s", live)
	}
	shell := env.read(filepath.Join(env.home, ".config", "omarchy", "shell.json"))
	if !strings.Contains(shell, "tesseract.clock") || strings.Contains(shell, "ryan.clock") {
		t.Fatalf("shell.json = %s", shell)
	}
	if _, err := os.Stat(filepath.Join(env.home, ".config", "omarchy", "plugins", "tesseract.clock", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(env.home, ".config", "omarchy", "plugins", "genie-metrics", "manifest.json")); err != nil {
		t.Fatal(err)
	}
	if got := env.log("omarchy-restart-shell"); len(got) != 1 || got[0] != "restart" {
		t.Fatalf("shell restart = %q", got)
	}
}
