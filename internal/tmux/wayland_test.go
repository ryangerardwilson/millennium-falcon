package tmux

import (
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func listenTestWayland(t *testing.T, dir, name string) {
	t.Helper()
	l, err := net.Listen("unix", filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			_ = c.Close()
		}
	}()
}

func TestResolveWaylandDisplayRepairsUnsetAndStale(t *testing.T) {
	runDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(runDir, "wayland-0.lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	dead, err := net.Listen("unix", filepath.Join(runDir, "wayland-0"))
	if err != nil {
		t.Fatal(err)
	}
	_ = dead.Close()
	listenTestWayland(t, runDir, "wayland-1")

	api := NewAPI(map[string]string{"XDG_RUNTIME_DIR": runDir})
	if got, ok := api.ResolveWaylandDisplay(); !ok || got != "wayland-1" {
		t.Fatalf("unset: got (%q, %v), want (wayland-1, true)", got, ok)
	}

	api.Env["WAYLAND_DISPLAY"] = "wayland-0"
	if got, ok := api.ResolveWaylandDisplay(); !ok || got != "wayland-1" {
		t.Fatalf("stale: got (%q, %v), want (wayland-1, true)", got, ok)
	}

	listenTestWayland(t, runDir, "wayland-2")
	api.Env["WAYLAND_DISPLAY"] = "wayland-2"
	if got, ok := api.ResolveWaylandDisplay(); !ok || got != "wayland-2" {
		t.Fatalf("live: got (%q, %v), want (wayland-2, true)", got, ok)
	}

	empty := NewAPI(map[string]string{"XDG_RUNTIME_DIR": t.TempDir(), "WAYLAND_DISPLAY": "wayland-missing"})
	if got, ok := empty.ResolveWaylandDisplay(); ok || got != "" {
		t.Fatalf("none live: got (%q, %v), want (\"\", false)", got, ok)
	}
}

func TestSyncWaylandDisplayUpdatesTmuxGlobalEnv(t *testing.T) {
	runDir := t.TempDir()
	listenTestWayland(t, runDir, "wayland-1")

	tmuxTmp := t.TempDir()
	api := NewAPI(map[string]string{
		"PATH":            os.Getenv("PATH"),
		"HOME":            t.TempDir(),
		"TMUX_TMPDIR":     tmuxTmp,
		"XDG_RUNTIME_DIR": runDir,
	})
	if _, err := api.Command("new-session", "-d", "-s", "waylandtest", "sleep 30"); err != nil {
		t.Skipf("tmux unavailable: %v", err)
	}
	t.Cleanup(func() { _, _ = api.Command("kill-server") })
	_, _ = api.Command("set-environment", "-g", "WAYLAND_DISPLAY", "wayland-0")

	if got := api.SyncWaylandDisplay(); got != "wayland-1" {
		t.Fatalf("SyncWaylandDisplay() = %q, want wayland-1", got)
	}
	if api.Env["WAYLAND_DISPLAY"] != "wayland-1" {
		t.Fatalf("api.Env[WAYLAND_DISPLAY] = %q, want wayland-1", api.Env["WAYLAND_DISPLAY"])
	}
	out, err := api.Command("show-environment", "-g", "WAYLAND_DISPLAY")
	if err != nil || strings.TrimSpace(out) != "WAYLAND_DISPLAY=wayland-1" {
		t.Fatalf("tmux global env = %q err=%v, want WAYLAND_DISPLAY=wayland-1", out, err)
	}
}
