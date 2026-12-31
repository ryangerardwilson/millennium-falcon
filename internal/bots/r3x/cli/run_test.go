package cli

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/config"
)

func stubRunApp(t *testing.T, fn func(config.AppConfig) int) {
	t.Helper()
	prev := runApp
	runApp = fn
	t.Cleanup(func() { runApp = prev })
}

func TestHelpAndVersionDoNotStartApp(t *testing.T) {
	stubRunApp(t, func(config.AppConfig) int {
		t.Fatal("runApp should not be called")
		return 1
	})

	var stdout, stderr bytes.Buffer
	if code := Main([]string{"help"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("help exit = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "mf r3x") {
		t.Fatalf("help output missing expected text: %s", stdout.String())
	}

	stdout.Reset()
	if code := Main([]string{"version"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("version exit = %d", code)
	}
	if strings.TrimSpace(stdout.String()) == "" {
		t.Fatal("version output was empty")
	}
}

func TestOpenAndPlayValidation(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := Main([]string{"open", filepath.Join(t.TempDir(), "missing")}, strings.NewReader(""), &stdout, &stderr); code == 0 {
		t.Fatal("open missing directory should fail")
	}
	if !strings.Contains(stderr.String(), "Music directory not found") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}

	stderr.Reset()
	if code := Main([]string{"play", filepath.Join(t.TempDir(), "missing.mp3")}, strings.NewReader(""), &stdout, &stderr); code == 0 {
		t.Fatal("play missing track should fail")
	}
	if !strings.Contains(stderr.String(), "Track not found") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}

func TestServeBootstrapsConfigAndServesThePlayer(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("HOME", filepath.Join(tmp, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(tmp, "xdg"))
	t.Setenv("MUSICA_DB", filepath.Join(tmp, "musica.sqlite"))
	t.Setenv("S3_ROOT", filepath.Join(tmp, "s3"))
	t.Setenv("S3_SSH", "")

	stubRunApp(t, func(config.AppConfig) int {
		t.Fatal("musica serve must not open the terminal player")
		return 1
	})
	previous := serveApp
	defer func() { serveApp = previous }()
	called := false
	serveApp = func(cfg config.AppConfig) int {
		called = true
		if cfg.MusicDir != filepath.Join(tmp, "home", "Music") {
			t.Fatalf("MusicDir = %q", cfg.MusicDir)
		}
		return 0
	}

	var stdout, stderr bytes.Buffer
	if code := Main([]string{"serve"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("serve exit = %d, stderr = %s", code, stderr.String())
	}
	if !called {
		t.Fatal("serveApp was not called")
	}
	if _, err := os.Stat(config.DefaultConfigPath()); err != nil {
		t.Fatalf("config was not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "xdg", "musica", "config.json")); !os.IsNotExist(err) {
		t.Fatalf("old config path was written: %v", err)
	}
}

func TestConfigAdoptsTheMusicaConfigBeforeEditing(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("MF_ROOT", filepath.Join(tmp, "mf"))
	t.Setenv("XDG_CONFIG_HOME", tmp)
	t.Setenv("VISUAL", "true")
	old := filepath.Join(tmp, "musica", "config.json")
	if err := os.MkdirAll(filepath.Dir(old), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(old, []byte(`{"music_dir": "/music/old"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	if code := Main([]string{"config"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("config exit = %d, stderr = %s", code, stderr.String())
	}
	got := config.LoadUserConfig(config.DefaultConfigPath())
	if got.MusicDir != "/music/old" {
		t.Fatalf("adopted MusicDir = %q", got.MusicDir)
	}
	if _, err := os.Stat(old); err != nil {
		t.Fatalf("old config was removed: %v", err)
	}
}

func TestEndStopsRunningSessionWithoutStartingApp(t *testing.T) {
	stubRunApp(t, func(config.AppConfig) int {
		t.Fatal("runApp should not be called")
		return 1
	})

	previous := endSession
	defer func() { endSession = previous }()
	called := false
	endSession = func() error {
		called = true
		return nil
	}

	var stdout, stderr bytes.Buffer
	if code := Main([]string{"end"}, strings.NewReader(""), &stdout, &stderr); code != 0 {
		t.Fatalf("end exit = %d, stderr = %s", code, stderr.String())
	}
	if !called {
		t.Fatal("endSession was not called")
	}
	if strings.TrimSpace(stdout.String()) != "musica ended" {
		t.Fatalf("end output = %q", stdout.String())
	}
}

func TestEndReportsMissingSession(t *testing.T) {
	previous := endSession
	defer func() { endSession = previous }()
	endSession = func() error { return errors.New("musica is not running") }

	var stdout, stderr bytes.Buffer
	if code := Main([]string{"end"}, strings.NewReader(""), &stdout, &stderr); code == 0 {
		t.Fatal("end succeeded without a running session")
	}
	if !strings.Contains(stderr.String(), "musica is not running") {
		t.Fatalf("end stderr = %q", stderr.String())
	}
}
