package bootstrap

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

type fakeS3 struct {
	archive []byte
	gets    int
}

func (f *fakeS3) Put(localPath, _ string) error {
	raw, err := os.ReadFile(localPath)
	if err != nil {
		return err
	}
	f.archive = raw
	return nil
}

func (f *fakeS3) Get(_, localPath string) error {
	f.gets++
	if len(f.archive) == 0 {
		return errors.New("not found")
	}
	return os.WriteFile(localPath, f.archive, 0o600)
}

func (f *fakeS3) List(_ string) ([]string, error) { return nil, nil }

func TestFreshLaptopBootstrapRestoresConfigSyncsSkillsAndWiresHarnesses(t *testing.T) {
	// Seed a valid backup archive in fakeS3 from a source layout.
	srcHome := t.TempDir()
	srcLayout := paths.Layout{Home: srcHome, Root: filepath.Join(srcHome, ".mf"), Runtime: t.TempDir()}
	if err := coreconfig.SaveYAMLFile(srcLayout.ShipConfig(), coreconfig.DefaultShipConfig()); err != nil {
		t.Fatal(err)
	}
	s3 := &fakeS3{}
	if _, err := coreconfig.Backup(srcLayout, s3); err != nil {
		t.Fatal(err)
	}

	// Simulate a brand-new laptop with nebula + git present and empty ~/.mf.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MF_ROOT", filepath.Join(home, ".mf"))
	t.Setenv("C3PO_ACTOR", "")
	for _, dir := range []string{".claude", ".codex", ".grok"} {
		if err := os.MkdirAll(filepath.Join(home, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	synced := false
	rep := Execute(Options{
		Layout: paths.Resolve(home),
		S3:     s3,
		LookPath: func(name string) (string, error) {
			return "/usr/bin/" + name, nil
		},
		SyncSkills: func() error {
			synced = true
			return nil
		},
	})
	if len(rep.Warnings) != 0 {
		t.Fatalf("unexpected warnings: %v", rep.Warnings)
	}
	if s3.gets != 1 || !synced {
		t.Fatalf("expected 1 restore and skills sync, got gets=%d synced=%v", s3.gets, synced)
	}
	if _, err := os.Stat(paths.Resolve(home).ShipConfig()); err != nil {
		t.Fatalf("ship.yaml not restored: %v", err)
	}

	mfBin := filepath.Join(home, ".local", "bin", "mf")
	for _, check := range []struct {
		path string
		want string
	}{
		{filepath.Join(home, ".agents", "AGENTS.md"), "mf r2d2 ast boundary"},
		{filepath.Join(home, ".gemini", "config", "mcp_config.json"), mfBin},
		{filepath.Join(home, ".gemini", "config", "hooks.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".claude.json"), mfBin},
		{filepath.Join(home, ".claude", "settings.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".codex", "config.toml"), "[mcp_servers.l337]"},
		{filepath.Join(home, ".codex", "hooks.json"), mfBin + " r2d2 ast hook"},
		{filepath.Join(home, ".grok", "config.toml"), "[[hooks.PreToolUse]]"},
	} {
		raw, err := os.ReadFile(check.path)
		if err != nil || !strings.Contains(string(raw), check.want) {
			t.Fatalf("%s missing %q: %v\n%s", check.path, check.want, err, raw)
		}
	}

	// Second run must be idempotent: keep existing ship.yaml, no second S3 restore.
	rep2 := Execute(Options{
		Layout:     paths.Resolve(home),
		S3:         s3,
		LookPath:   func(name string) (string, error) { return "/usr/bin/" + name, nil },
		SyncSkills: func() error { return nil },
	})
	if s3.gets != 1 {
		t.Fatalf("expected second run not to restore over existing ship.yaml, gets=%d", s3.gets)
	}
	if len(rep2.Warnings) != 0 {
		t.Fatalf("unexpected second-run warnings: %v", rep2.Warnings)
	}
}

func TestBootstrapWithoutNebulaWarnsGracefully(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("MF_ROOT", filepath.Join(home, ".mf"))
	t.Setenv("C3PO_ACTOR", "")
	rep := Execute(Options{
		Layout:   paths.Resolve(home),
		LookPath: func(string) (string, error) { return "", errors.New("not found") },
	})
	if len(rep.Warnings) == 0 {
		t.Fatalf("expected warning when nebula is missing")
	}
}
