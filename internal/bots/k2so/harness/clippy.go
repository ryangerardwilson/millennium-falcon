package harness

import (
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/clippy"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/brokerwire"
)

// clippyOp copies req.Stdin to the operator's Wayland clipboard outside the
// sandbox via wl-copy. The sandbox never sees WAYLAND_DISPLAY or the Wayland
// socket, and cannot read the clipboard. The copied text is never printed or
// stored in harness_step.
func (b *Broker) clippyOp(s *Session, req brokerwire.Request, stdout, stderr io.Writer) int {
	if len(req.Args) != 0 || len(req.Stdin) == 0 {
		fmt.Fprintln(stderr, "usage: c3po clippy [text...]")
		return 2
	}
	env, _ := waylandEnv(operatorEnv(b.Env), b.Host.RuntimeDir)
	bin, err := agentBinary("wl-copy", envValue(env, "PATH"))
	if err != nil {
		fmt.Fprintln(stderr, "wl-copy is required.")
		b.recordClippy(s.ID, 1)
		return 1
	}
	if err := (clippy.WLCopy{Bin: bin, Env: env}).Copy(string(req.Stdin), nil); err != nil {
		fmt.Fprintln(stderr, err.Error())
		b.recordClippy(s.ID, 1)
		return 1
	}
	fmt.Fprintln(stdout, "copied")
	b.recordClippy(s.ID, 0)
	return 0
}

func (b *Broker) recordClippy(sessionID string, code int) {
	checks := []Check{{Name: "clippy", Result: "allowed"}, exitCheck(code), lever(leverReversible)}
	_ = recordStep(sessionID, "run", "executed", "c3po clippy", checks)
}

// waylandEnv ensures env carries a live WAYLAND_DISPLAY (and XDG_RUNTIME_DIR
// when runtimeDir is set) if one can be resolved. When WAYLAND_DISPLAY is
// already set and accepting connections, it is kept. Otherwise, runtimeDir
// (or XDG_RUNTIME_DIR in env) is scanned for a live wayland-* Unix socket
// (skipping *.lock). When no live socket is found on disk, an existing
// WAYLAND_DISPLAY is preserved and ok is true; an unset WAYLAND_DISPLAY
// returns ok = false.
func waylandEnv(env []string, runtimeDir string) ([]string, bool) {
	rd := envValue(env, "XDG_RUNTIME_DIR")
	if rd == "" && runtimeDir != "" {
		rd = runtimeDir
		env = setEnv(env, "XDG_RUNTIME_DIR", rd)
	}
	wd := envValue(env, "WAYLAND_DISPLAY")
	if wd != "" && isLiveWaylandSocket(waylandSocketPath(rd, wd)) {
		return env, true
	}
	if found, ok := discoverWaylandSocket(rd); ok {
		return setEnv(env, "WAYLAND_DISPLAY", found), true
	}
	return env, wd != ""
}

func waylandSocketPath(runtimeDir, display string) string {
	if filepath.IsAbs(display) || runtimeDir == "" {
		return display
	}
	return filepath.Join(runtimeDir, display)
}

func discoverWaylandSocket(runtimeDir string) (string, bool) {
	if runtimeDir == "" {
		return "", false
	}
	matches, _ := filepath.Glob(filepath.Join(runtimeDir, "wayland-*"))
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
