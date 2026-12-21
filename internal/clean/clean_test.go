package clean

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestPlanLeavesTheCacheFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	cache := filepath.Join(home, ".cache", "go-build")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(cache, "old")
	if err := os.WriteFile(file, []byte("cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if code := Run([]string{"plan"}, &out, &out); code != 0 {
		t.Fatalf("plan: %s", out.String())
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("plan removed the cache file")
	}
	body, err := os.ReadFile(filepath.Join(home, ".tesseract", "state", "clean", "plan.json"))
	if err != nil || !strings.Contains(string(body), cache) {
		t.Fatalf("plan = %s", body)
	}
}

func TestRunWithoutConfigRemovesTheCacheFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	file := writeOldCache(t, home)
	var out strings.Builder
	if code := Run([]string{"run"}, &out, &out); code != 0 {
		t.Fatalf("run: %s", out.String())
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("run left the cache file")
	}
}

func TestPlanOnlyConfigLeavesTheCacheFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	file := writeOldCache(t, home)
	cfg := filepath.Join(home, ".tesseract", "config")
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "clean.json"), []byte(`{"plan_only":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if code := Run([]string{"run"}, &out, &out); code != 0 {
		t.Fatalf("run: %s", out.String())
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatal("plan-only run removed the cache file")
	}
}

func TestAcceptedRunRemovesOnlyTheCacheFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	file := writeOldCache(t, home)
	beside := filepath.Join(home, ".cache", "keep-me")
	if err := os.WriteFile(beside, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(home, ".tesseract", "config")
	if err := os.MkdirAll(cfg, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfg, "clean.json"), []byte(`{"plan_only":false,"accept":["cache"],"keep_days":7}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	if code := Run([]string{"run"}, &out, &out); code != 0 {
		t.Fatalf("run: %s", out.String())
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("accepted run left the cache file")
	}
	if _, err := os.Stat(beside); err != nil {
		t.Fatal("run removed a file outside the cache root")
	}
}

func TestDiskWithoutConfigRemovesTheCacheFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	file := writeOldCache(t, home)
	var out strings.Builder
	if code := Run([]string{"disk"}, &out, &out); code != 0 {
		t.Fatalf("disk: %s", out.String())
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("disk left the cache file")
	}
}

func TestStatusIsIdle(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	var out strings.Builder
	if code := Run([]string{"status"}, &out, &out); code != 0 {
		t.Fatalf("status: %s", out.String())
	}
	if !strings.Contains(out.String(), "idle") {
		t.Fatalf("status = %s", out.String())
	}
}

func writeOldCache(t *testing.T, home string) string {
	t.Helper()
	cache := filepath.Join(home, ".cache", "go-build")
	if err := os.MkdirAll(cache, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(cache, "old")
	if err := os.WriteFile(file, []byte("cache"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := time.Now().Add(-8 * 24 * time.Hour)
	if err := os.Chtimes(file, old, old); err != nil {
		t.Fatal(err)
	}
	return file
}
