package tool

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureGrokLauncherDefersToOmarchyPackageAndRetiresStaleOverrides(t *testing.T) {
	home := t.TempDir()
	sysGrok := filepath.Join(t.TempDir(), "grok")
	if err := os.WriteFile(sysGrok, []byte("#!/bin/sh\necho omarchy-grok\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MF_SYSTEM_GROK_BIN", sysGrok)

	grokBin := filepath.Join(home, ".grok", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(grokBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grokBin, []byte("#!/bin/sh\necho legacy\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	linkPath := filepath.Join(home, ".local", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(linkPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(grokBin, linkPath); err != nil {
		t.Fatal(err)
	}
	dispatcher := filepath.Join(home, ".local", "state", "omarchy", "agent-accounts", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(dispatcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dispatcher, []byte(grokDispatcherScript), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := EnsureGrokLauncher(home); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(linkPath); !os.IsNotExist(err) {
		t.Fatalf("expected stale ~/.local/bin/grok symlink to be removed, err=%v", err)
	}
	if _, err := os.Lstat(dispatcher); !os.IsNotExist(err) {
		t.Fatalf("expected legacy tesseract grok dispatcher to be removed, err=%v", err)
	}
}

func TestEnsureGrokLauncherReplacesK2soShimAndPreservesAccountSelection(t *testing.T) {
	t.Setenv("MF_SYSTEM_GROK_BIN", filepath.Join(t.TempDir(), "absent-grok"))
	home := t.TempDir()
	grokBin := filepath.Join(home, ".grok", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(grokBin), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(grokBin, []byte("#!/bin/sh\nprintf 'bin=%s home=%s pin=%s args=%s\\n' \"$0\" \"${GROK_HOME:-}\" \"${OMARCHY_AGENT_GROK_HOME:-}\" \"$*\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	dispatcher := filepath.Join(home, ".local", "state", "omarchy", "agent-accounts", "bin", "grok")
	if err := os.MkdirAll(filepath.Dir(dispatcher), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dispatcher, []byte("#!/bin/bash\nexec /tmp/k2so grok \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}

	if err := EnsureGrokLauncher(home); err != nil {
		t.Fatal(err)
	}

	link, err := os.Readlink(filepath.Join(home, ".local", "bin", "grok"))
	if err != nil || link != grokBin {
		t.Fatalf("~/.local/bin/grok -> %q %v, want %q", link, err, grokBin)
	}

	stubBin := t.TempDir()
	if err := os.WriteFile(filepath.Join(stubBin, "omarchy-agent-account-home"), []byte("#!/bin/sh\necho /accounts/grok-alt\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(dispatcher, "--version")
	cmd.Env = []string{"HOME=" + home, "PATH=" + stubBin + ":/usr/bin:/bin"}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("run dispatcher: %v\n%s", err, out)
	}
	want := "bin=" + grokBin + " home=/accounts/grok-alt pin=/accounts/grok-alt args=--version"
	if strings.TrimSpace(string(out)) != want {
		t.Fatalf("dispatcher output = %q, want %q", strings.TrimSpace(string(out)), want)
	}
}

func TestEnsureGrokLauncherSkipsWhenGrokBinaryMissing(t *testing.T) {
	home := t.TempDir()
	if err := EnsureGrokLauncher(home); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(home, ".local", "bin", "grok"),
		filepath.Join(home, ".local", "state", "omarchy", "agent-accounts", "bin", "grok"),
	} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Fatalf("%s should not exist when ~/.grok/bin/grok is missing", p)
		}
	}
}
