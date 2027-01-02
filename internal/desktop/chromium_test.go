package desktop

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func expectedCRXExtID(t *testing.T, pemPath string) string {
	t.Helper()
	pubDER, err := exec.Command("openssl", "rsa", "-in", pemPath, "-pubout", "-outform", "DER").Output()
	if err != nil {
		t.Fatalf("openssl rsa pubout: %v", err)
	}
	sum := sha256.Sum256(pubDER)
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

func assertChromeFlags(t *testing.T, home, flags string) {
	t.Helper()
	for _, want := range []string{
		"--ozone-platform=wayland",
		"--ozone-platform-hint=wayland",
		"--enable-features=TouchpadOverscrollHistoryNavigation,OverlayScrollbar,AcceleratedVideoDecodeLinuxGL,AcceleratedVideoDecodeLinuxZeroCopyGL,AcceleratedVideoEncoder",
		"--password-store=gnome-libsecret",
		"--no-default-browser-check",
		"--no-first-run",
		"--user-data-dir=" + filepath.Join(home, ".config", "google-chrome-cdp"),
		"--remote-debugging-port=9222",
		"--custom-durable-flag=keep",
	} {
		if !strings.Contains(flags, want) {
			t.Fatalf("chrome-flags.conf missing %q:\n%s", want, flags)
		}
	}
	for _, bad := range []string{"--load-extension", "~", "rgwos", "/extension/theme"} {
		if strings.Contains(flags, bad) {
			t.Fatalf("chrome-flags.conf holds forbidden %q:\n%s", bad, flags)
		}
	}
}

func assertChromeCRX(t *testing.T, env *testEnv, crxDir string) (string, string) {
	t.Helper()
	pemPath := filepath.Join(crxDir, "extension.pem")
	pemInfo, err := os.Stat(pemPath)
	if err != nil || pemInfo.Mode().Perm() != 0o600 {
		t.Fatalf("extension.pem missing or wrong mode: %v %v", pemInfo, err)
	}
	crxPath := filepath.Join(crxDir, "tesseract-extension.crx")
	crxBytes, err := os.ReadFile(crxPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(crxBytes) < 16 || !bytes.Equal(crxBytes[:4], []byte("Cr24")) || binary.LittleEndian.Uint32(crxBytes[4:8]) != 3 {
		t.Fatalf("invalid CRX3 header: len=%d magic=%q", len(crxBytes), crxBytes[:min(4, len(crxBytes))])
	}
	extID := expectedCRXExtID(t, pemPath)
	updatesPath := filepath.Join(crxDir, "updates.xml")
	updatesBody := env.read(updatesPath)
	for _, want := range []string{"appid='" + extID + "'", "codebase='file://" + crxPath + "'", "version='0.2.0'"} {
		if !strings.Contains(updatesBody, want) {
			t.Fatalf("updates.xml missing %q:\n%s", want, updatesBody)
		}
	}
	return extID, updatesPath
}

func assertChromePolicies(t *testing.T, env *testEnv, policyDir, extID, updatesPath string) {
	t.Helper()
	for file, want := range map[string]string{
		"color.json":                        `"BrowserThemeColor":"#000000"`,
		"omarchy.json":                      `"MetricsReportingEnabled":false`,
		"omarchy-extensions.json":           "aakndbfnmnahdggmjaipjfobeemaelkm",
		"tesseract-notifications.json":      `"DefaultNotificationsSetting": 2`,
		"tesseract-chromium-extension.json": `"CommandLineFlagSecurityWarningsEnabled": false`,
	} {
		if body := env.read(filepath.Join(policyDir, file)); !strings.Contains(body, want) {
			t.Fatalf("policy %s missing %q:\n%s", file, want, body)
		}
	}
	for _, stale := range []string{"rgwos-chromium-extension.json", "rgwos-extension-settings.json", "rgwos-notifications.json"} {
		if _, err := os.Stat(filepath.Join(policyDir, stale)); !os.IsNotExist(err) {
			t.Fatalf("stale policy %s still exists", stale)
		}
	}
	var extPolicy struct {
		MergeList []string `json:"PolicyDictionaryMultipleSourceMergeList"`
		Settings  map[string]struct {
			Mode      string `json:"installation_mode"`
			UpdateURL string `json:"update_url"`
		} `json:"ExtensionSettings"`
	}
	extRaw := env.read(filepath.Join(policyDir, "tesseract-extension-settings.json"))
	if strings.Contains(extRaw, "@TESSERACT_") {
		t.Fatalf("unreplaced placeholder in tesseract-extension-settings.json:\n%s", extRaw)
	}
	if err := json.Unmarshal([]byte(extRaw), &extPolicy); err != nil {
		t.Fatalf("parse tesseract-extension-settings.json: %v\n%s", err, extRaw)
	}
	if len(extPolicy.MergeList) != 1 || extPolicy.MergeList[0] != "ExtensionSettings" {
		t.Fatalf("merge list = %#v", extPolicy.MergeList)
	}
	entry, ok := extPolicy.Settings[extID]
	if !ok || entry.Mode != "force_installed" || entry.UpdateURL != "file://"+updatesPath {
		t.Fatalf("extension policy entry = %#v (ok=%v) want id=%s update_url=file://%s", entry, ok, extID, updatesPath)
	}
	opEntry, ok := extPolicy.Settings["aeblfdkhhhdcdjpifhhbdiojplfjncoa"]
	if !ok || opEntry.Mode != "force_installed" || opEntry.UpdateURL != "https://clients2.google.com/service/update2/crx" {
		t.Fatalf("1Password policy entry = %#v (ok=%v)", opEntry, ok)
	}
	assertPasswordManagerPolicy(t, env, policyDir)
}

func assertPasswordManagerPolicy(t *testing.T, env *testEnv, policyDir string) {
	t.Helper()
	var pmPolicy struct {
		PasswordManagerEnabled         *bool    `json:"PasswordManagerEnabled"`
		PasswordManagerPasskeysEnabled *bool    `json:"PasswordManagerPasskeysEnabled"`
		PasswordLeakDetectionEnabled   *bool    `json:"PasswordLeakDetectionEnabled"`
		PasswordSharingEnabled         *bool    `json:"PasswordSharingEnabled"`
		SyncTypesListDisabled          []string `json:"SyncTypesListDisabled"`
	}
	raw := env.read(filepath.Join(policyDir, "tesseract-password-manager.json"))
	if err := json.Unmarshal([]byte(raw), &pmPolicy); err != nil {
		t.Fatalf("parse tesseract-password-manager.json: %v\n%s", err, raw)
	}
	for name, ptr := range map[string]*bool{
		"PasswordManagerEnabled":         pmPolicy.PasswordManagerEnabled,
		"PasswordManagerPasskeysEnabled": pmPolicy.PasswordManagerPasskeysEnabled,
		"PasswordLeakDetectionEnabled":   pmPolicy.PasswordLeakDetectionEnabled,
		"PasswordSharingEnabled":         pmPolicy.PasswordSharingEnabled,
	} {
		if ptr == nil || *ptr {
			t.Fatalf("tesseract-password-manager.json %s = %v, want false", name, ptr)
		}
	}
	if len(pmPolicy.SyncTypesListDisabled) != 1 || pmPolicy.SyncTypesListDisabled[0] != "passwords" {
		t.Fatalf("SyncTypesListDisabled = %#v, want [passwords]", pmPolicy.SyncTypesListDisabled)
	}
}

func TestApplyDesktopRepairsChromeFlagsCRXAndPolicies(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")

	flagsPath := filepath.Join(env.config, "chrome-flags.conf")
	env.write(flagsPath, "--ozone-platform=wayland\n--load-extension=/usr/share/omarchy/default/chromium/extensions/copy-url\n--custom-durable-flag=keep\n")
	extDir := filepath.Join(env.home, ".mf", "app", "chromium", "extension")
	themeDir := filepath.Join(extDir, "theme")
	env.write(filepath.Join(themeDir, "manifest.json"), `{"name":"stale-theme"}`+"\n")
	policyDir := os.Getenv("TESSERACT_CHROMIUM_POLICY_DIR")
	env.write(filepath.Join(policyDir, "color.json"), `{"BrowserThemeColor":"#000000"}`+"\n")
	env.write(filepath.Join(policyDir, "omarchy.json"), `{"MetricsReportingEnabled":false}`+"\n")
	env.write(filepath.Join(policyDir, "omarchy-extensions.json"), `{"ExtensionSettings":{"aakndbfnmnahdggmjaipjfobeemaelkm":{"installation_mode":"force_installed"}}}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-chromium-extension.json"), `{}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-extension-settings.json"), `{}`+"\n")
	env.write(filepath.Join(policyDir, "rgwos-notifications.json"), `{}`+"\n")

	env.mustRun("apply", "desktop")

	manifestBody := env.read(filepath.Join(extDir, "manifest.json"))
	if !strings.Contains(manifestBody, `"tesseract-chromium-extension"`) || !strings.Contains(manifestBody, `"chrome_url_overrides"`) || strings.Contains(manifestBody, `"chrome://`) {
		t.Fatalf("unexpected extension manifest:\n%s", manifestBody)
	}
	if body := env.read(filepath.Join(extDir, "src", "newtab.html")); !strings.Contains(body, "#000000") {
		t.Fatalf("newtab.html missing black background:\n%s", body)
	}
	if _, err := os.Stat(themeDir); !os.IsNotExist(err) {
		t.Fatalf("retired theme extension dir still exists: %v", err)
	}
	ensurePath := filepath.Join(env.home, ".mf", "bin", "tesseract-ensure-chromium")
	if info, err := os.Stat(ensurePath); err != nil || info.Mode().Perm() != 0o755 {
		t.Fatalf("ensure script missing or not executable: %v %v", info, err)
	}

	assertChromeFlags(t, env.home, env.read(flagsPath))
	crxDir := filepath.Join(env.home, ".mf", "app", "chromium", "crx")
	extID, updatesPath := assertChromeCRX(t, env, crxDir)
	assertChromePolicies(t, env, policyDir, extID, updatesPath)

	// Re-applying must reuse extension.pem and keep the exact same extension ID.
	env.mustRun("apply", "desktop")
	if got := expectedCRXExtID(t, filepath.Join(crxDir, "extension.pem")); got != extID {
		t.Fatalf("extension ID drifted across re-apply: %s -> %s", extID, got)
	}
}

func TestEnsureChromiumUpdatesUserFilesWhenPolicyDirUnwritable(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")
	env.mustRun("apply", "desktop")

	roDir := filepath.Join(t.TempDir(), "ro-policies")
	if err := os.MkdirAll(roDir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(roDir, 0o755) })

	flagsPath := filepath.Join(env.config, "chrome-flags.conf")
	env.write(flagsPath, "--load-extension=/usr/share/omarchy/default/chromium/extensions/copy-url\n")
	crxDir := filepath.Join(env.home, ".mf", "app", "chromium", "crx")
	_ = os.Remove(filepath.Join(crxDir, "tesseract-extension.crx"))
	_ = os.Remove(filepath.Join(crxDir, "updates.xml"))

	fakeBin := t.TempDir()
	if err := os.WriteFile(filepath.Join(fakeBin, "sudo"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	cmd := exec.Command(filepath.Join(env.home, ".mf", "bin", "tesseract-ensure-chromium"))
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
	flags := env.read(flagsPath)
	if !strings.Contains(flags, "--no-first-run") || strings.Contains(flags, "--load-extension") {
		t.Fatalf("user flags were not updated before failing on policy dir:\n%s", flags)
	}
	if _, err := os.Stat(filepath.Join(crxDir, "tesseract-extension.crx")); err != nil {
		t.Fatalf("CRX was not rebuilt before failing on policy dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(crxDir, "updates.xml")); err != nil {
		t.Fatalf("updates.xml was not rebuilt before failing on policy dir: %v", err)
	}
}

func TestApplyDesktopUnifiesGrokLauncher(t *testing.T) {
	t.Setenv("MF_SYSTEM_GROK_BIN", filepath.Join(t.TempDir(), "absent-grok"))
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

func TestApplyDesktopTurnsOffAMissingGrokSidebar(t *testing.T) {
	env := newEnv(t)
	env.write(filepath.Join(env.config, "hypr", "hyprland.lua"), "-- hyprland\n")
	env.liveLook("tesseract", "JetBrainsMono Nerd Font", filepath.Join(env.home, "bg.png"))
	env.mustRun("snapshot", "desktop")

	config := filepath.Join(env.home, ".grok", "config.toml")
	env.write(config, "[features]\nterminal_theme = true\n")

	env.mustRun("apply", "desktop")

	got := env.read(config)
	if got != "[features]\nterminal_theme = true\nsidebar = false\n" {
		t.Fatalf("config.toml:\n%s", got)
	}
}
