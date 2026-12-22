package tmux

import (
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ResolveWaylandDisplay returns a live Wayland display name for api.Env.
// When WAYLAND_DISPLAY is already set and accepting connections, it is
// returned as-is. Otherwise, XDG_RUNTIME_DIR/wayland-* (skipping *.lock) is
// scanned for a live Unix socket. If none is accepting connections, ok is false.
func (api *API) ResolveWaylandDisplay() (string, bool) {
	if api == nil || api.Env == nil {
		return "", false
	}
	wd := strings.TrimSpace(api.Env["WAYLAND_DISPLAY"])
	rd := strings.TrimSpace(api.Env["XDG_RUNTIME_DIR"])
	if wd != "" && isLiveWaylandSocket(waylandSocketPath(rd, wd)) {
		return wd, true
	}
	if rd == "" {
		return "", false
	}
	matches, _ := filepath.Glob(filepath.Join(rd, "wayland-*"))
	sort.Strings(matches)
	for _, p := range matches {
		if strings.HasSuffix(p, ".lock") {
			continue
		}
		if isLiveWaylandSocket(p) {
			return filepath.Base(p), true
		}
	}
	return "", false
}

// SyncWaylandDisplay resolves a live Wayland display socket, stores it in
// api.Env["WAYLAND_DISPLAY"], and updates tmux's global WAYLAND_DISPLAY
// environment when a server is running. Returns the resolved display name or "".
func (api *API) SyncWaylandDisplay() string {
	wd, ok := api.ResolveWaylandDisplay()
	if !ok {
		return ""
	}
	api.Env["WAYLAND_DISPLAY"] = wd
	_, _ = api.run([]string{"set-environment", "-g", "WAYLAND_DISPLAY", wd}, false)
	return wd
}

func waylandSocketPath(runtimeDir, display string) string {
	if filepath.IsAbs(display) || runtimeDir == "" {
		return display
	}
	return filepath.Join(runtimeDir, display)
}

func isLiveWaylandSocket(path string) bool {
	if path == "" {
		return false
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode()&os.ModeSocket == 0 {
		return false
	}
	conn, err := net.DialTimeout("unix", path, 200*time.Millisecond)
	if err != nil {
		return false
	}
	_ = conn.Close()
	return true
}
