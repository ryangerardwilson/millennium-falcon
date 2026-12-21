package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestApplyBtopSwitchesDefaultThemeToCurrentAndPreservesConfig(t *testing.T) {
	env := newEnv(t)
	env.write(env.hypr("hyprland.lua"), entryLua)
	original := strings.Join([]string{
		"#? Config file for btop v.1.4.8",
		`#* color_theme = "commented"`,
		`color_theme = "Default"`,
		"theme_background = true",
		"update_ms = 2000",
		"save_config_on_exit = true",
		"",
	}, "\n")
	confPath := filepath.Join(env.config, "btop", "btop.conf")
	env.write(confPath, original)

	env.mustRun("apply", "desktop")

	got := env.read(confPath)
	want := strings.Replace(original, `color_theme = "Default"`, `color_theme = "current"`, 1)
	if got != want {
		t.Fatalf("btop.conf =\n%s\nwant:\n%s", got, want)
	}
	linkPath := filepath.Join(env.config, "btop", "themes", "current.theme")
	target, err := os.Readlink(linkPath)
	if err != nil {
		t.Fatalf("readlink %s: %v", linkPath, err)
	}
	wantTarget := filepath.Join(env.home, ".local", "state", "omarchy", "current", "theme", "btop.theme")
	if target != wantTarget {
		t.Fatalf("current.theme -> %q, want %q", target, wantTarget)
	}
	if calls := env.log("omarchy-restart-btop"); len(calls) != 1 {
		t.Fatalf("omarchy-restart-btop calls = %q, want 1", calls)
	}

	// Second apply sees matching config and symlink, so btop is not reloaded again.
	os.Remove(filepath.Join(env.stub, "omarchy-restart-btop.log"))
	env.mustRun("apply", "desktop")
	if calls := env.log("omarchy-restart-btop"); len(calls) != 0 {
		t.Fatalf("matching btop reloaded again: %q", calls)
	}
}

func TestApplyBtopCreatesOrAppendsColorTheme(t *testing.T) {
	env := newEnv(t)
	env.write(env.hypr("hyprland.lua"), entryLua)

	env.mustRun("apply", "desktop")

	confPath := filepath.Join(env.config, "btop", "btop.conf")
	if got := env.read(confPath); got != "color_theme = \"current\"\n" {
		t.Fatalf("created btop.conf = %q", got)
	}

	env.write(confPath, "theme_background = true")
	env.mustRun("apply", "desktop")
	if got := env.read(confPath); got != "theme_background = true\ncolor_theme = \"current\"\n" {
		t.Fatalf("appended btop.conf = %q", got)
	}
}
