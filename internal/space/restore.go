package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"strings"
	"time"
)

// RestoreOptions configures workspace layout replay.
type RestoreOptions struct {
	PendingOnly  bool
	LayoutPath   string
	ReadyTimeout time.Duration
	MapTimeout   time.Duration
	PollInterval time.Duration
	Sleep        func(time.Duration)
}

// RestoreReport summarizes what RestoreLayout restored.
type RestoreReport struct {
	Skipped    bool     `json:"skipped,omitempty"`
	Workspaces int      `json:"workspaces"`
	Restored   int      `json:"restored"`
	Warnings   []string `json:"warnings,omitempty"`
}

type fullscreenTarget struct {
	addr string
	mode int
}

type restoreState struct {
	run        Runner
	opts       RestoreOptions
	claimed    map[string]bool
	byID       map[string]string
	fullscreen []fullscreenTarget
	report     RestoreReport
}

// RestoreSavedLayout loads the persisted workspace layout file, checks --pending
// gating (clearing pending_restore atomically before launching apps), and
// replays every workspace's exact BSP tiling layout onto Hyprland.
func RestoreSavedLayout(run Runner, opts RestoreOptions) (RestoreReport, error) {
	path := opts.LayoutPath
	if path == "" {
		path = LayoutPath()
	}
	snap, err := LoadLayout(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) && opts.PendingOnly {
			return RestoreReport{Skipped: true}, nil
		}
		return RestoreReport{}, err
	}
	if opts.PendingOnly && !snap.PendingRestore {
		return RestoreReport{Skipped: true}, nil
	}
	if snap.PendingRestore {
		if err := ClearPending(path); err != nil {
			return RestoreReport{}, fmt.Errorf("clear pending_restore: %w", err)
		}
	}
	return RestoreLayout(run, snap, opts)
}

// RestoreLayout replays snap onto Hyprland, preserving every workspace's exact
// dwindle BSP split tree, child order, split ratios, floating geometry,
// fullscreen states, and active workspace/window focus.
func RestoreLayout(run Runner, snap LayoutSnapshot, opts RestoreOptions) (RestoreReport, error) {
	opts = withRestoreDefaults(opts)
	if len(snap.Workspaces) == 0 {
		return RestoreReport{Skipped: true}, nil
	}
	if err := waitHyprlandReady(run, opts); err != nil {
		return RestoreReport{}, err
	}

	st := &restoreState{
		run:     run,
		opts:    opts,
		claimed: map[string]bool{},
		byID:    map[string]string{},
	}

	// Mark already-running windows so we never mistake pre-existing windows for
	// newly launched ones, while allowing single-instance multi-window browsers
	// to claim unallocated windows if needed.
	existing, _ := listLayoutClients(run)
	preExisting := map[string]layoutClientJSON{}
	for _, c := range existing {
		preExisting[c.Address] = c
	}

	for _, ws := range snap.Workspaces {
		st.report.Workspaces++
		st.fullscreen = st.fullscreen[:0]
		if ws.Root != nil {
			if _, err := st.replayTree(ws.ID, ws.Root, "", "", preExisting); err != nil {
				st.report.Warnings = append(st.report.Warnings, fmt.Sprintf("ws %d: %v", ws.ID, err))
			}
		}
		for _, fl := range ws.Floating {
			st.restoreFloating(ws.ID, fl, preExisting)
		}
		for _, fs := range st.fullscreen {
			st.applyFullscreen(fs.addr, fs.mode)
		}
	}

	st.restoreActiveFocus(snap)
	return st.report, nil
}

func withRestoreDefaults(opts RestoreOptions) RestoreOptions {
	if opts.ReadyTimeout <= 0 {
		opts.ReadyTimeout = 15 * time.Second
	}
	if opts.MapTimeout <= 0 {
		opts.MapTimeout = 15 * time.Second
	}
	if opts.PollInterval <= 0 {
		opts.PollInterval = 150 * time.Millisecond
	}
	if opts.Sleep == nil {
		opts.Sleep = time.Sleep
	}
	return opts
}

func waitHyprlandReady(run Runner, opts RestoreOptions) error {
	deadline := time.Now().Add(opts.ReadyTimeout)
	for {
		out, err := run("monitors", "-j")
		if err == nil && len(strings.TrimSpace(string(out))) > 2 {
			return nil
		}
		if !time.Now().Before(deadline) {
			if err != nil {
				return fmt.Errorf("hyprland not ready: %w", err)
			}
			return errors.New("hyprland monitors not ready")
		}
		opts.Sleep(opts.PollInterval)
	}
}

// replayTree builds node onto wsID in preorder:
//  1. If anchorAddr is empty, place node's leftmost leaf as the root window.
//  2. For a split node (First, Second):
//     a. Focus anchorA, arm `layoutmsg preselect r|d`, and place Second's
//        leftmost leaf (addrB).
//     b. Verify live geometry of (anchorA, addrB) and self-heal orientation
//        (`togglesplit`) or order (`swapsplit`) if the app ignored preselect.
//     c. Apply `splitratio exact <ratio>` when non-50/50.
//     d. Recurse into First (already anchored at anchorA) and Second (already
//        anchored at addrB).
func (st *restoreState) replayTree(wsID int, node *TileNode, anchorAddr string, preselect SplitDir, preExisting map[string]layoutClientJSON) (string, error) {
	if node == nil {
		return "", nil
	}
	if node.Window != nil {
		if anchorAddr != "" && preselect == "" {
			// Leaf was already placed as its parent's anchor.
			return anchorAddr, nil
		}
		addr, err := st.placeWindow(wsID, *node.Window, anchorAddr, preselect, preExisting)
		if err != nil {
			return "", err
		}
		st.queueFullscreen(addr, node.Window.Fullscreen)
		return addr, nil
	}

	// Internal split node.
	addrA := anchorAddr
	if addrA == "" {
		firstWin := node.First.FirstLeaf()
		if firstWin == nil {
			return st.replayTree(wsID, node.Second, "", "", preExisting)
		}
		var err error
		addrA, err = st.placeWindow(wsID, *firstWin, "", "", preExisting)
		if err != nil {
			return "", err
		}
		st.queueFullscreen(addrA, firstWin.Fullscreen)
	}

	secondWin := node.Second.FirstLeaf()
	if secondWin == nil {
		return st.replayTree(wsID, node.First, addrA, "", preExisting)
	}

	addrB, err := st.placeWindow(wsID, *secondWin, addrA, node.Split, preExisting)
	if err != nil {
		st.report.Warnings = append(st.report.Warnings, fmt.Sprintf("ws %d window %s: %v", wsID, secondWin.Class, err))
		_, _ = st.replayTree(wsID, node.First, addrA, "", preExisting)
		return addrA, nil
	}
	st.queueFullscreen(addrB, secondWin.Fullscreen)

	// Self-heal split orientation, order, and exact ratio before recursing into subtrees.
	st.enforceSplitGeometry(addrA, addrB, node.Split, node.Ratio)

	if node.First != nil && node.First.Window == nil {
		if _, err := st.replayTree(wsID, node.First, addrA, "", preExisting); err != nil {
			st.report.Warnings = append(st.report.Warnings, fmt.Sprintf("ws %d first subtree: %v", wsID, err))
		}
	}
	if node.Second != nil && node.Second.Window == nil {
		if _, err := st.replayTree(wsID, node.Second, addrB, "", preExisting); err != nil {
			st.report.Warnings = append(st.report.Warnings, fmt.Sprintf("ws %d second subtree: %v", wsID, err))
		}
	}
	return addrA, nil
}

func (st *restoreState) placeWindow(wsID int, win WindowSpec, anchorAddr string, dir SplitDir, preExisting map[string]layoutClientJSON) (string, error) {
	// If an unclaimed window of the same class already exists on wsID (idempotent
	// rerun) or was spawned as an extra window by a single-instance browser, claim it.
	if existing, ok := st.findClaimableExisting(wsID, win, preExisting); ok {
		if existing.Workspace.ID != wsID {
			st.armSplitTarget(wsID, anchorAddr, dir)
			_ = dispatch(st.run, luaMoveWindowToWorkspace(wsID, existing.Address))
		}
		st.claimed[existing.Address] = true
		st.byID[win.ID] = existing.Address
		st.report.Restored++
		return existing.Address, nil
	}

	if len(win.Argv) == 0 {
		return "", fmt.Errorf("no launch command for %s", win.Class)
	}

	beforeClients, _ := listLayoutClients(st.run)
	beforeSet := map[string]bool{}
	for _, c := range beforeClients {
		beforeSet[c.Address] = true
	}

	st.armSplitTarget(wsID, anchorAddr, dir)

	if err := dispatch(st.run, luaExecCmd(wsID, win)); err != nil {
		return "", fmt.Errorf("exec %s: %w", win.Class, err)
	}

	mapped, ok := st.waitForNewWindow(beforeSet, win)
	if !ok {
		return "", fmt.Errorf("timed out waiting for %s window to map", win.Class)
	}

	// If the application ignored the workspace rule and opened elsewhere, rescue
	// it cleanly into the exact preselected split slot on wsID.
	if mapped.Workspace.ID != wsID {
		st.armSplitTarget(wsID, anchorAddr, dir)
		_ = dispatch(st.run, luaMoveWindowToWorkspace(wsID, mapped.Address))
	}

	st.claimed[mapped.Address] = true
	st.byID[win.ID] = mapped.Address
	st.report.Restored++
	return mapped.Address, nil
}

func (st *restoreState) armSplitTarget(wsID int, anchorAddr string, dir SplitDir) {
	_ = dispatch(st.run, focusWorkspace(wsID))
	if anchorAddr != "" && dir != "" {
		_ = dispatch(st.run, luaFocusWindow(anchorAddr))
		_ = dispatch(st.run, luaLayout("preselect "+preselectArg(dir)))
	}
}

func preselectArg(dir SplitDir) string {
	if dir == SplitVertical {
		return "d"
	}
	return "r"
}

func (st *restoreState) findClaimableExisting(wsID int, win WindowSpec, preExisting map[string]layoutClientJSON) (layoutClientJSON, bool) {
	clients, err := listLayoutClients(st.run)
	if err != nil {
		return layoutClientJSON{}, false
	}
	// First check for an unclaimed window of the same class already on the target workspace.
	for _, c := range clients {
		if st.claimed[c.Address] || isEphemeralClient(c) {
			continue
		}
		if c.Workspace.ID == wsID && sameWindowClass(c, win) {
			return c, true
		}
	}
	// For single-instance browsers (Chrome), also claim an extra window that
	// appeared during this restore run (not pre-existing before restore started).
	if win.Kind == KindBrowser {
		for _, c := range clients {
			if st.claimed[c.Address] || isEphemeralClient(c) {
				continue
			}
			if _, wasBefore := preExisting[c.Address]; !wasBefore && sameWindowClass(c, win) {
				return c, true
			}
		}
	}
	return layoutClientJSON{}, false
}

func (st *restoreState) waitForNewWindow(before map[string]bool, win WindowSpec) (layoutClientJSON, bool) {
	deadline := time.Now().Add(st.opts.MapTimeout)
	var fallback *layoutClientJSON
	for {
		clients, err := listLayoutClients(st.run)
		if err == nil {
			for i := range clients {
				c := clients[i]
				if before[c.Address] || st.claimed[c.Address] || isEphemeralClient(c) {
					continue
				}
				if sameWindowClass(c, win) {
					return c, true
				}
				if fallback == nil {
					cp := c
					fallback = &cp
				}
			}
		}
		if !time.Now().Before(deadline) {
			if fallback != nil {
				return *fallback, true
			}
			return layoutClientJSON{}, false
		}
		st.opts.Sleep(st.opts.PollInterval)
	}
}

func sameWindowClass(c layoutClientJSON, win WindowSpec) bool {
	lc := strings.ToLower(strings.TrimSpace(c.Class))
	li := strings.ToLower(strings.TrimSpace(c.InitialClass))
	wc := strings.ToLower(strings.TrimSpace(win.Class))
	wi := strings.ToLower(strings.TrimSpace(win.InitialClass))
	if wc != "" && (lc == wc || li == wc) {
		return true
	}
	if wi != "" && (lc == wi || li == wi) {
		return true
	}
	return false
}

func (st *restoreState) enforceSplitGeometry(addrA, addrB string, dir SplitDir, ratio float64) {
	a, b, ok := lookupPair(st.run, addrA, addrB)
	if ok {
		dx := absInt(a.At[0] - b.At[0])
		dy := absInt(a.At[1] - b.At[1])
		isHoriz := dx >= dy
		wantHoriz := dir == SplitHorizontal
		if isHoriz != wantHoriz {
			_ = dispatch(st.run, luaFocusWindow(addrA))
			_ = dispatch(st.run, luaLayout("togglesplit"))
			a, b, ok = lookupPair(st.run, addrA, addrB)
		}
		if ok {
			inverted := (wantHoriz && a.At[0] > b.At[0]) || (!wantHoriz && a.At[1] > b.At[1])
			if inverted {
				_ = dispatch(st.run, luaFocusWindow(addrA))
				_ = dispatch(st.run, luaLayout("swapsplit"))
			}
		}
	}
	if ratio > 0 && math.Abs(ratio-1.0) > 0.03 {
		_ = dispatch(st.run, luaFocusWindow(addrA))
		_ = dispatch(st.run, luaLayout(fmt.Sprintf("splitratio exact %.3f", ratio)))
	}
}

func (st *restoreState) restoreFloating(wsID int, win WindowSpec, preExisting map[string]layoutClientJSON) {
	addr, err := st.placeWindow(wsID, win, "", "", preExisting)
	if err != nil {
		st.report.Warnings = append(st.report.Warnings, fmt.Sprintf("ws %d floating %s: %v", wsID, win.Class, err))
		return
	}
	_ = dispatch(st.run, luaSetFloating(addr))
	if win.W > 0 && win.H > 0 {
		_ = dispatch(st.run, luaResizeWindow(win.W, win.H, addr))
	}
	_ = dispatch(st.run, luaMoveWindowPos(win.X, win.Y, addr))
	st.queueFullscreen(addr, win.Fullscreen)
}

func (st *restoreState) queueFullscreen(addr string, mode int) {
	if mode > 0 && addr != "" {
		st.fullscreen = append(st.fullscreen, fullscreenTarget{addr: addr, mode: mode})
	}
}

func (st *restoreState) applyFullscreen(addr string, mode int) {
	if mode <= 0 || addr == "" {
		return
	}
	_ = dispatch(st.run, luaFocusWindow(addr))
	_ = dispatch(st.run, luaFullscreen(addr, mode))
}

func (st *restoreState) restoreActiveFocus(snap LayoutSnapshot) {
	if snap.ActiveWorkspace > 0 {
		_ = dispatch(st.run, focusWorkspace(snap.ActiveWorkspace))
	}
	if snap.ActiveWindowID != "" {
		if addr, ok := st.byID[snap.ActiveWindowID]; ok && addr != "" {
			_ = dispatch(st.run, luaFocusWindow(addr))
		}
	}
}

func luaFocusWindow(addr string) string {
	return fmt.Sprintf(`hl.dsp.focus({ window = "address:%s" })`, addr)
}

func luaMoveWindowToWorkspace(wsID int, addr string) string {
	return fmt.Sprintf(`hl.dsp.window.move({ workspace = "%d", follow = false, window = "address:%s" })`, wsID, addr)
}

func luaLayout(arg string) string {
	return fmt.Sprintf(`hl.dsp.layout(%s)`, luaQuote(arg))
}

func luaSetFloating(addr string) string {
	return fmt.Sprintf(`hl.dsp.window.float({ action = "on", window = "address:%s" })`, addr)
}

func luaResizeWindow(w, h int, addr string) string {
	return fmt.Sprintf(`hl.dsp.window.resize({ x = %d, y = %d, relative = false, window = "address:%s" })`, w, h, addr)
}

func luaMoveWindowPos(x, y int, addr string) string {
	return fmt.Sprintf(`hl.dsp.window.move({ x = %d, y = %d, relative = false, window = "address:%s" })`, x, y, addr)
}

func luaFullscreen(addr string, mode int) string {
	name := "fullscreen"
	if mode == 1 {
		name = "maximized"
	}
	return fmt.Sprintf(`hl.dsp.window.fullscreen({ mode = "%s", action = "set", window = "address:%s" })`, name, addr)
}

func luaExecCmd(wsID int, win WindowSpec) string {
	cmd := joinShellArgs(win.Argv)
	if win.Cwd != "" && win.Kind != KindTmux && win.Kind != KindTerminal && win.Kind != KindBrowser {
		cmd = fmt.Sprintf("bash -lc %s", shellQuote(fmt.Sprintf("cd %s 2>/dev/null || true; exec %s", shellQuote(win.Cwd), cmd)))
	}
	return fmt.Sprintf(`hl.dsp.exec_cmd(%s, { workspace = "%d" })`, luaQuote(cmd), wsID)
}

func luaQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`)
	return `"` + r.Replace(s) + `"`
}

func joinShellArgs(argv []string) string {
	quoted := make([]string, len(argv))
	for i, a := range argv {
		quoted[i] = shellQuote(a)
	}
	return strings.Join(quoted, " ")
}

func shellQuote(s string) string {
	if s == "" {
		return "''"
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func listLayoutClients(run Runner) ([]layoutClientJSON, error) {
	raw, err := query(run, "clients")
	if err != nil {
		return nil, err
	}
	var clients []layoutClientJSON
	if err := json.Unmarshal(raw, &clients); err != nil {
		return nil, err
	}
	return clients, nil
}

func lookupPair(run Runner, addrA, addrB string) (layoutClientJSON, layoutClientJSON, bool) {
	clients, err := listLayoutClients(run)
	if err != nil {
		return layoutClientJSON{}, layoutClientJSON{}, false
	}
	var a, b layoutClientJSON
	foundA, foundB := false, false
	for _, c := range clients {
		if c.Address == addrA {
			a, foundA = c, true
		} else if c.Address == addrB {
			b, foundB = c, true
		}
	}
	return a, b, foundA && foundB
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
