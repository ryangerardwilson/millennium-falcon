package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestApplyDesktopWritesAlacrittyAndZathura(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")

	alacrittyPath := filepath.Join(env.config, "alacritty", "alacritty.toml")
	zathuraPath := filepath.Join(env.config, "zathura", "zathurarc")
	env.write(alacrittyPath, "# overwritten by update\n")

	env.mustRun("apply", "desktop")

	wantAlacritty, err := os.ReadFile(filepath.Join("..", "..", "alacritty", "alacritty.toml"))
	if err != nil {
		t.Fatal(err)
	}
	wantZathura, err := os.ReadFile(filepath.Join("..", "..", "zathura", "zathurarc"))
	if err != nil {
		t.Fatal(err)
	}
	gotAlacritty := env.read(alacrittyPath)
	if gotAlacritty != string(wantAlacritty) {
		t.Fatalf("alacritty.toml mismatch:\ngot:\n%s\nwant:\n%s", gotAlacritty, wantAlacritty)
	}
	for _, want := range []string{
		`general.import = [ "~/.local/state/omarchy/current/theme/alacritty.toml" ]`,
		`TERM = "xterm-256color"`,
		`osc52 = "CopyPaste"`,
		`padding.x = 14`,
		`decorations = "None"`,
	} {
		if !strings.Contains(gotAlacritty, want) {
			t.Fatalf("alacritty.toml missing %q", want)
		}
	}
	gotZathura := env.read(zathuraPath)
	if gotZathura != string(wantZathura) {
		t.Fatalf("zathurarc mismatch:\ngot:\n%s\nwant:\n%s", gotZathura, wantZathura)
	}
	for _, want := range []string{
		`set recolor true`,
		`set default-bg "#000000"`,
		`map = zoom in`,
	} {
		if !strings.Contains(gotZathura, want) {
			t.Fatalf("zathurarc missing %q", want)
		}
	}

	// Matching files should not be rewritten on a subsequent apply.
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	for _, p := range []string{alacrittyPath, zathuraPath} {
		if err := os.Chtimes(p, past, past); err != nil {
			t.Fatal(err)
		}
	}
	env.mustRun("apply", "desktop")
	for _, p := range []string{alacrittyPath, zathuraPath} {
		info, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if !info.ModTime().Equal(past) {
			t.Fatalf("%s was rewritten despite matching contents and mode", p)
		}
		if info.Mode().Perm() != 0o644 {
			t.Fatalf("%s mode = %o, want 644", p, info.Mode().Perm())
		}
	}
}
