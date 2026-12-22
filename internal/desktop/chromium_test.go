package desktop

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func expectedChromiumExtID(t *testing.T, dir string) string {
	t.Helper()
	realDir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		realDir = dir
	}
	sum := sha256.Sum256([]byte(realDir))
	hexStr := hex.EncodeToString(sum[:])[:32]
	var b strings.Builder
	for _, ch := range hexStr {
		var nibble byte
		if ch >= '0' && ch <= '9' {
			nibble = byte(ch - '0')
		} else {
			nibble = byte(ch-'a') + 10
		}
		b.WriteByte('a' + nibble)
	}
	return b.String()
}

func TestApplyDesktopRepairsChromiumFlagsLocalStateAndPolicies(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")

	// Seed Omarchy-like regressions: tilde load-extension, missing tesseract paths,
	// extra custom flag to preserve, Omarchy color.json (must be preserved), stale
	// companion theme dir (must be removed), and retired rgwos policies.
	flagsPath := filepath.Join(env.config, "chromium-flags.conf")
	env.write(flagsPath, "--ozone-platform=wayland\n--load-extension=~/.local/share/omarchy/default/chromium/extensions/copy-url\n--custom-durable-flag=keep\n")
	extDir := filepath.Join(env.home, ".tesseract", "app", "chromium", "extension")
	themeDir := filepath.Join(extDir, "theme")
	env.write(filepath.Join(themeDir, "manifest.json"), `{"name":"stale-theme"}`+"\n")
	policyDir := os.Getenv("TESSERACT_CHROMIUM_POLICY_DIR")
	env.write(filepath.Join(policyDir, "color.json"), `{"BrowserThemeColor":"#000000"}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-chromium-extension.json"), `{}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-extension-settings.json"), `{}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-notifications.json"), `{}`+"\n")

	env.mustRun("apply", "desktop")

	if body := env.read(filepath.Join(extDir, "manifest.json")); !strings.Contains(body, `"tesseract-chromium-extension"`) {
		t.Fatalf("extension manifest missing renamed name:\n%s", body)
	}
	if _, err := os.Stat(themeDir); !os.IsNotExist(err) {
		t.Fatalf("retired theme extension dir still exists: %v", err)
	}
	ensurePath := filepath.Join(env.home, ".tesseract", "bin", "tesseract-ensure-chromium")
	info, err := os.Stat(ensurePath)
	if err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("ensure script missing or not executable: %v %v", info, err)
	}

	flags := env.read(flagsPath)
	for _, want := range []string{
		"--ozone-platform=wayland",
		"--ozone-platform-hint=wayland",
		"--enable-features=TouchpadOverscrollHistoryNavigation,OverlayScrollbar,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder",
		"--load-extension=" + os.Getenv("TESSERACT_CHROMIUM_COPY_URL") + "," + extDir + "\n",
		"--password-store=gnome-libsecret",
		"--no-default-browser-check",
		"--custom-durable-flag=keep",
	} {
		if !strings.Contains(flags, want) {
			t.Fatalf("chromium-flags.conf missing %q:\n%s", want, flags)
		}
	}
	if strings.Contains(flags, "~") || strings.Contains(flags, "rgwos") || strings.Contains(flags, "/extension/theme") {
		t.Fatalf("chromium-flags.conf holds tilde, rgwos, or retired theme:\n%s", flags)
	}

	var localState struct {
		Browser struct {
			Experiments []string `json:"enabled_labs_experiments"`
		} `json:"browser"`
	}
	if err := json.Unmarshal([]byte(env.read(filepath.Join(env.config, "chromium", "Local State"))), &localState); err != nil {
		t.Fatal(err)
	}
	foundExp := false
	for _, exp := range localState.Browser.Experiments {
		if exp == "extensions-on-chrome-urls" {
			foundExp = true
		}
	}
	if !foundExp {
		t.Fatalf("Local State missing extensions-on-chrome-urls: %+v", localState)
	}

	if body := env.read(filepath.Join(policyDir, "color.json")); !strings.Contains(body, `"BrowserThemeColor":"#000000"`) {
		t.Fatalf("Omarchy color.json was not preserved:\n%s", body)
	}
	for _, stale := range []string{"rgwos-chromium-extension.json", "rgwos-extension-settings.json", "rgwos-notifications.json"} {
		if _, err := os.Stat(filepath.Join(policyDir, stale)); !os.IsNotExist(err) {
			t.Fatalf("stale policy %s still exists", stale)
		}
	}
	extSettings := env.read(filepath.Join(policyDir, "tesseract-extension-settings.json"))
	if id := expectedChromiumExtID(t, extDir); !strings.Contains(extSettings, id) {
		t.Fatalf("tesseract-extension-settings.json missing computed id %s:\n%s", id, extSettings)
	}
	if strings.Contains(extSettings, "@TESSERACT_") {
		t.Fatalf("unreplaced placeholder in tesseract-extension-settings.json:\n%s", extSettings)
	}
	if body := env.read(filepath.Join(policyDir, "tesseract-notifications.json")); !strings.Contains(body, `"DefaultNotificationsSetting": 2`) {
		t.Fatalf("tesseract-notifications.json:\n%s", body)
	}
	if body := env.read(filepath.Join(policyDir, "tesseract-chromium-extension.json")); !strings.Contains(body, `"CommandLineFlagSecurityWarningsEnabled": false`) {
		t.Fatalf("tesseract-chromium-extension.json:\n%s", body)
	}
}

func TestEnsureChromiumUpdatesUserFilesWhenPolicyDirUnwritable(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")
	env.mustRun("apply", "desktop")

	// Make policy dir unwritable and remove sudo from PATH to simulate no passwordless sudo.
	roDir := filepath.Join(t.TempDir(), "ro-policies")
	if err := os.MkdirAll(roDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roDir, 0o755) })

	flagsPath := filepath.Join(env.config, "chromium-flags.conf")
	env.write(flagsPath, "--load-extension=~/.local/share/omarchy/default/chromium/extensions/copy-url\n")
	_ = os.Remove(filepath.Join(env.config, "chromium", "Local State"))

	fakeBin := t.TempDir()
	// Shadow sudo with a stub that exits 1 so sudo -n fails deterministically.
	if err := os.WriteFile(filepath.Join(fakeBin, "sudo"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(filepath.Join(env.home, ".tesseract", "bin", "tesseract-ensure-chromium"))
	cmd.Env = append(os.Environ(),
		"TESSERACT_CHROMIUM_POLICY_DIR="+roDir,
		"PATH="+fakeBin+":/usr/bin:/bin",
	)
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("expected failure on unwritable policy dir, got ok:\n%s", out)
	}
	if !strings.Contains(string(out), "not writable") {
		t.Fatalf("expected unwritable policy dir message, got:\n%s", out)
	}
	if !strings.Contains(env.read(flagsPath), filepath.Join(env.home, ".tesseract", "app", "chromium", "extension")) {
		t.Fatalf("user flags were not updated before failing on policy dir")
	}
	if !strings.Contains(env.read(filepath.Join(env.config, "chromium", "Local State")), "extensions-on-chrome-urls") {
		t.Fatalf("Local State was not updated before failing on policy dir")
	}
}

func TestApplyDesktopUnifiesGrokLauncher(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")

	grokBin := filepath.Join(env.home, ".grok", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(grokBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grokBin, []byte("#!/bin/sh\necho grok-build\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dispatcher := filepath.Join(env.home, ".local", "state", "omarchy", "agent-accounts", "bin", "grok")
	env.write(dispatcher, "#!/bin/bash\nexec /home/ryan/.local/bin/k2so grok \"$@\"\n")

	env.mustRun("apply", "desktop")

	gotLink, err := os.Readlink(filepath.Join(env.home, ".local", "bin", "grok"))
	if err != nil || gotLink != grokBin {
		t.Fatalf("~/.local/bin/grok link = %q %v, want %q", gotLink, err, grokBin)
	}
	body := env.read(dispatcher)
	if !strings.Contains(body, `exec "$HOME/.grok/bin/grok" "$@"`) || strings.Contains(body, "k2so") {
		t.Fatalf("unexpected grok dispatcher:\n%s", body)
	}
}
