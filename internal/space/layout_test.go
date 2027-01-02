package space

import (
	"encoding/json"
	"fmt"
	"math"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func winRect(id string, x, y, w, h int) WindowSpec {
	return WindowSpec{
		ID:          id,
		Kind:        KindTerminal,
		Class:       "omarchy-terminal",
		WorkspaceID: 1,
		X:           x,
		Y:           y,
		W:           w,
		H:           h,
		Argv:        []string{"alacritty", "--class=omarchy-terminal"},
	}
}

func TestBuildTileTreeSingleWindow(t *testing.T) {
	root := BuildTileTree([]WindowSpec{winRect("w1", 0, 26, 1280, 694)})
	if root == nil || root.Window == nil || root.Window.ID != "w1" {
		t.Fatalf("expected single leaf w1, got %+v", root)
	}
}

func TestBuildTileTreeTwoSideBySideRatios(t *testing.T) {
	// 50/50 split with 10px gap: left [10..635], right [645..1270]
	half := BuildTileTree([]WindowSpec{
		winRect("w1", 10, 36, 625, 674),
		winRect("w2", 645, 36, 625, 674),
	})
	if half.Split != SplitHorizontal {
		t.Fatalf("split = %q, want horizontal", half.Split)
	}
	if math.Abs(half.Ratio-1.0) > 0.02 {
		t.Fatalf("ratio = %.3f, want ~1.0", half.Ratio)
	}
	if half.First.Window.ID != "w1" || half.Second.Window.ID != "w2" {
		t.Fatalf("leaves = (%v, %v), want (w1, w2)", half.First.Window, half.Second.Window)
	}

	// 60/40 split: left 600px, right 400px -> Hyprland ratio = 2 * 0.6 = 1.2
	asym := BuildTileTree([]WindowSpec{
		winRect("w1", 0, 0, 600, 700),
		winRect("w2", 600, 0, 400, 700),
	})
	if asym.Split != SplitHorizontal {
		t.Fatalf("split = %q, want horizontal", asym.Split)
	}
	if math.Abs(asym.Ratio-1.2) > 0.02 {
		t.Fatalf("ratio = %.3f, want ~1.200", asym.Ratio)
	}
}

func TestBuildTileTreeTwoStacked(t *testing.T) {
	root := BuildTileTree([]WindowSpec{
		winRect("top", 0, 26, 1280, 340),
		winRect("bot", 0, 376, 1280, 344),
	})
	if root.Split != SplitVertical {
		t.Fatalf("split = %q, want vertical", root.Split)
	}
	if root.First.Window.ID != "top" || root.Second.Window.ID != "bot" {
		t.Fatalf("leaves = (%v, %v), want (top, bot)", root.First.Window, root.Second.Window)
	}
}

func TestBuildTileTreeThreeWayRightStacked(t *testing.T) {
	// [A | (B / C)]
	root := BuildTileTree([]WindowSpec{
		winRect("A", 0, 0, 640, 700),
		winRect("B", 640, 0, 640, 350),
		winRect("C", 640, 350, 640, 350),
	})
	if root.Split != SplitHorizontal {
		t.Fatalf("root.Split = %q, want horizontal", root.Split)
	}
	if root.First.Window == nil || root.First.Window.ID != "A" {
		t.Fatalf("root.First = %+v, want leaf A", root.First)
	}
	if root.Second.Split != SplitVertical {
		t.Fatalf("root.Second.Split = %q, want vertical", root.Second.Split)
	}
	if root.Second.First.Window.ID != "B" || root.Second.Second.Window.ID != "C" {
		t.Fatalf("right stack = (%+v, %+v), want (B, C)", root.Second.First, root.Second.Second)
	}
}

func TestBuildTileTreeThreeWayLeftStacked(t *testing.T) {
	// [(A / B) | C]
	root := BuildTileTree([]WindowSpec{
		winRect("A", 0, 0, 768, 350),
		winRect("B", 0, 350, 768, 350),
		winRect("C", 768, 0, 512, 700),
	})
	if root.Split != SplitHorizontal {
		t.Fatalf("root.Split = %q, want horizontal", root.Split)
	}
	if math.Abs(root.Ratio-1.2) > 0.02 {
		t.Fatalf("root.Ratio = %.3f, want ~1.200", root.Ratio)
	}
	if root.First.Split != SplitVertical {
		t.Fatalf("root.First.Split = %q, want vertical", root.First.Split)
	}
	if root.First.First.Window.ID != "A" || root.First.Second.Window.ID != "B" {
		t.Fatalf("left stack = (%+v, %+v), want (A, B)", root.First.First, root.First.Second)
	}
	if root.Second.Window == nil || root.Second.Window.ID != "C" {
		t.Fatalf("root.Second = %+v, want leaf C", root.Second)
	}
}

func TestBuildTileTreeFourWayGrid(t *testing.T) {
	// [(A / B) | (C / D)]
	root := BuildTileTree([]WindowSpec{
		winRect("A", 0, 0, 640, 350),
		winRect("B", 0, 350, 640, 350),
		winRect("C", 640, 0, 640, 350),
		winRect("D", 640, 350, 640, 350),
	})
	if root.Split != SplitHorizontal {
		t.Fatalf("root.Split = %q, want horizontal", root.Split)
	}
	if root.First.Split != SplitVertical || root.Second.Split != SplitVertical {
		t.Fatalf("expected two vertical subtrees, got %+v and %+v", root.First, root.Second)
	}
	if root.First.First.Window.ID != "A" || root.First.Second.Window.ID != "B" ||
		root.Second.First.Window.ID != "C" || root.Second.Second.Window.ID != "D" {
		t.Fatalf("unexpected 4-way leaves")
	}
}

func TestBuildTileTreeNonGuillotineFallback(t *testing.T) {
	// Pinwheel geometry has no clean guillotine line; fallbackSplit must still
	// partition all 4 windows without dropping any leaf.
	root := BuildTileTree([]WindowSpec{
		winRect("A", 0, 0, 700, 300),
		winRect("B", 700, 0, 300, 700),
		winRect("C", 300, 700, 700, 300),
		winRect("D", 0, 300, 300, 700),
	})
	if got := countTileLeaves(root); got != 4 {
		t.Fatalf("fallback leaf count = %d, want 4", got)
	}
}

type fakeInspector struct {
	home        string
	cmdlines    map[int][]string
	cwds        map[int]string
	children    map[int][]int
	tmuxClients map[int]string
	chromeTabs  []string
	desktopExec map[string][]string
}

func (f fakeInspector) HomeDir() string { return f.home }
func (f fakeInspector) Cmdline(pid int) ([]string, error) {
	return f.cmdlines[pid], nil
}
func (f fakeInspector) Cwd(pid int) (string, error) {
	return f.cwds[pid], nil
}
func (f fakeInspector) Children(pid int) ([]int, error) {
	return f.children[pid], nil
}
func (f fakeInspector) TmuxClientSessions() (map[int]string, error) {
	return f.tmuxClients, nil
}
func (f fakeInspector) ChromeTabURLs() ([]string, error) {
	return f.chromeTabs, nil
}
func (f fakeInspector) DesktopExec(class, initialClass string) ([]string, error) {
	if cmd, ok := f.desktopExec[class]; ok {
		return cmd, nil
	}
	return f.desktopExec[initialClass], nil
}

func TestSnapshotLayoutAppClassifiersAndFilters(t *testing.T) {
	workspaces := []layoutWorkspaceJSON{
		{ID: -98, Name: "special:scratchpad", Monitor: "eDP-1"},
		{ID: 1, Name: "1", Monitor: "eDP-1"},
		{ID: 2, Name: "2", Monitor: "eDP-1"},
		{ID: 3, Name: "3", Monitor: "eDP-1"},
	}
	clients := []layoutClientJSON{
		// Ephemeral / filtered clients:
		{Address: "0xdead1", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 1}, Class: "omarchy-launcher", PID: 1},
		{Address: "0xdead2", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 1}, Class: "org.omarchy.musica", PID: 2},
		{Address: "0xdead3", Mapped: false, Workspace: layoutWorkspaceJSON{ID: 1}, Class: "omarchy-terminal", PID: 3},
		{Address: "0xdead4", Mapped: true, Hidden: true, Workspace: layoutWorkspaceJSON{ID: 1}, Class: "omarchy-terminal", PID: 4},
		{Address: "0xdead5", Mapped: true, Workspace: layoutWorkspaceJSON{ID: -98}, Class: "omarchy-terminal", PID: 5},
		// Workspace 1: omarchy-tmux attached to super
		{Address: "0x101", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 1}, At: [2]int{0, 26}, Size: [2]int{1280, 694}, Class: "omarchy-tmux", Title: "TMUX", PID: 100},
		// Workspace 2: google-chrome + chrome webapp + floating generic app
		{Address: "0x201", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 2}, At: [2]int{0, 26}, Size: [2]int{640, 694}, Class: "google-chrome", Title: "Netflix - Google Chrome", PID: 200},
		{Address: "0x202", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 2}, At: [2]int{640, 26}, Size: [2]int{640, 694}, Class: "chrome-app.clickup.com__-Default", Title: "ClickUp", PID: 210},
		{Address: "0x203", Mapped: true, Floating: true, Workspace: layoutWorkspaceJSON{ID: 2}, At: [2]int{100, 100}, Size: [2]int{500, 400}, Class: "com.example.Notes", Title: "Notes", PID: 220},
		// Workspace 3: left terminal running mf cp docs, right zathura with Bible PDF (active)
		{Address: "0x301", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 3}, At: [2]int{0, 26}, Size: [2]int{640, 694}, Class: "omarchy-terminal", Title: "alacritty", PID: 300},
		{Address: "0x302", Mapped: true, Fullscreen: 2, Workspace: layoutWorkspaceJSON{ID: 3}, At: [2]int{640, 26}, Size: [2]int{640, 694}, Class: "org.pwmt.zathura", Title: "bible.pdf", PID: 310},
	}
	active := activeWorkspaceJSON{ID: 3, LastWindow: "0x302"}

	wsJSON, _ := json.Marshal(workspaces)
	clJSON, _ := json.Marshal(clients)
	acJSON, _ := json.Marshal(active)

	run := func(args ...string) ([]byte, error) {
		switch args[0] {
		case "workspaces":
			return wsJSON, nil
		case "clients":
			return clJSON, nil
		case "activeworkspace":
			return acJSON, nil
		default:
			return nil, fmt.Errorf("unexpected hyprctl %v", args)
		}
	}

	insp := fakeInspector{
		home: "/home/ryan",
		cmdlines: map[int][]string{
			100: {"alacritty", "--class=omarchy-tmux", "--title=TMUX"},
			101: {"tmux", "attach-session", "-t", "=super"},
			200: {"/opt/google/chrome/chrome", "--remote-debugging-port=9222"},
			210: {"/opt/google/chrome/chrome", "--app=https://app.clickup.com/"},
			220: {"/usr/bin/notes"},
			300: {"alacritty", "--class=omarchy-terminal"},
			301: {"/bin/bash"},
			302: {"mf", "cp", "docs"},
			310: {"/usr/bin/zathura", "/home/ryan/Books/1611_king_james_the_holy_bible.pdf"},
		},
		cwds: map[int]string{
			300: "/home/ryan",
			301: "/home/ryan/OpenSource/millennium-falcon",
			302: "/home/ryan/OpenSource/millennium-falcon",
		},
		children: map[int][]int{
			100: {101},
			300: {301},
			301: {302},
		},
		tmuxClients: map[int]string{101: "super"},
		chromeTabs:  []string{"https://www.netflix.com/browse", "https://github.com/ryangerardwilson/millennium-falcon"},
		desktopExec: map[string][]string{"com.example.Notes": {"/usr/bin/notes", "--restore"}},
	}

	now := time.Date(2027, 1, 2, 6, 0, 0, 0, time.UTC)
	snap, err := SnapshotLayout(run, insp, true, now)
	if err != nil {
		t.Fatalf("SnapshotLayout: %v", err)
	}
	if !snap.PendingRestore || snap.Version != LayoutSnapshotVersion {
		t.Fatalf("unexpected header: %+v", snap)
	}
	if snap.ActiveWorkspace != 3 || snap.ActiveWindowID == "" {
		t.Fatalf("active workspace/window = (%d, %q)", snap.ActiveWorkspace, snap.ActiveWindowID)
	}
	if len(snap.Workspaces) != 3 {
		t.Fatalf("workspace count = %d, want 3", len(snap.Workspaces))
	}

	// Workspace 1: omarchy-tmux
	ws1 := snap.Workspaces[0]
	if ws1.ID != 1 || ws1.Root == nil || ws1.Root.Window == nil {
		t.Fatalf("ws1 unexpected: %+v", ws1)
	}
	if ws1.Root.Window.Kind != KindTmux || ws1.Root.Window.TmuxSession != "super" {
		t.Fatalf("ws1 window = %+v", ws1.Root.Window)
	}

	// Workspace 2: chrome with CDP tabs + webapp + floating generic
	ws2 := snap.Workspaces[1]
	if ws2.Root == nil || ws2.Root.Split != SplitHorizontal {
		t.Fatalf("ws2 root = %+v", ws2.Root)
	}
	browser := ws2.Root.First.Window
	if browser.Kind != KindBrowser || len(browser.Tabs) != 2 {
		t.Fatalf("ws2 browser = %+v", browser)
	}
	webapp := ws2.Root.Second.Window
	if webapp.Kind != KindWebApp || !strings.Contains(strings.Join(webapp.Argv, " "), "--app=https://app.clickup.com/") {
		t.Fatalf("ws2 webapp = %+v", webapp)
	}
	if len(ws2.Floating) != 1 || ws2.Floating[0].Class != "com.example.Notes" || ws2.Floating[0].W != 500 {
		t.Fatalf("ws2 floating = %+v", ws2.Floating)
	}

	// Workspace 3: terminal (cwd + safe TUI) | zathura (PDF + fullscreen)
	ws3 := snap.Workspaces[2]
	term := ws3.Root.First.Window
	if term.Kind != KindTerminal || term.Cwd != "/home/ryan/OpenSource/millennium-falcon" {
		t.Fatalf("ws3 terminal = %+v", term)
	}
	if !strings.Contains(strings.Join(term.Argv, " "), "mf cp docs") {
		t.Fatalf("ws3 terminal should preserve safe TUI command, argv=%v", term.Argv)
	}
	zath := ws3.Root.Second.Window
	if zath.Kind != KindZathura || zath.Fullscreen != 2 || len(zath.Argv) != 2 || zath.Argv[1] != "/home/ryan/Books/1611_king_james_the_holy_bible.pdf" {
		t.Fatalf("ws3 zathura = %+v", zath)
	}
	if snap.ActiveWindowID != zath.ID {
		t.Fatalf("ActiveWindowID = %q, want %q", snap.ActiveWindowID, zath.ID)
	}
}

func TestSnapshotLayoutPreservesTiledCrusade(t *testing.T) {
	wsJSON, _ := json.Marshal([]layoutWorkspaceJSON{{ID: 1, Name: "1", Monitor: "eDP-1"}})
	clJSON, _ := json.Marshal([]layoutClientJSON{
		{Address: "0x101", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 1}, At: [2]int{0, 26}, Size: [2]int{640, 694}, Class: "omarchy-terminal", Title: "Terminal", PID: 100},
		{Address: "0x102", Mapped: true, Workspace: layoutWorkspaceJSON{ID: 1}, At: [2]int{640, 26}, Size: [2]int{640, 694}, Class: "org.omarchy.crusade", Title: "CRUSADE", PID: 110},
	})
	acJSON, _ := json.Marshal(activeWorkspaceJSON{ID: 1, LastWindow: "0x102"})
	run := func(args ...string) ([]byte, error) {
		switch args[0] {
		case "workspaces":
			return wsJSON, nil
		case "clients":
			return clJSON, nil
		case "activeworkspace":
			return acJSON, nil
		default:
			return nil, fmt.Errorf("unexpected %v", args)
		}
	}
	insp := fakeInspector{
		home: "/home/ryan",
		cmdlines: map[int][]string{
			100: {"alacritty", "--class=omarchy-terminal"},
			110: {"/usr/bin/alacritty", "--class", "org.omarchy.crusade", "--title", "CRUSADE", "-e", "/home/ryan/.local/bin/mf", "cockpit", "crusade", "open"},
		},
	}
	snap, err := SnapshotLayout(run, insp, true, time.Now().UTC())
	if err != nil {
		t.Fatalf("SnapshotLayout: %v", err)
	}
	if len(snap.Workspaces) != 1 || snap.Workspaces[0].Root == nil || snap.Workspaces[0].Root.Split != SplitHorizontal {
		t.Fatalf("unexpected workspace layout: %+v", snap.Workspaces)
	}
	crusade := snap.Workspaces[0].Root.Second.Window
	if crusade == nil || crusade.Class != "org.omarchy.crusade" || len(crusade.Argv) == 0 {
		t.Fatalf("crusade window not preserved: %+v", crusade)
	}
}

func TestSaveLoadClearPendingAndPendingIdempotency(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state", "workspace-layout.json")
	snap := LayoutSnapshot{
		Version:        LayoutSnapshotVersion,
		CapturedAt:     time.Date(2027, 1, 2, 6, 0, 0, 0, time.UTC),
		PendingRestore: true,
		Workspaces: []WorkspaceLayout{
			{ID: 1, Name: "1", Root: &TileNode{Window: func() *WindowSpec { w := winRect("w1", 0, 26, 1280, 694); return &w }()}},
		},
	}
	if err := SaveLayout(path, snap); err != nil {
		t.Fatalf("SaveLayout: %v", err)
	}
	loaded, err := LoadLayout(path)
	if err != nil {
		t.Fatalf("LoadLayout: %v", err)
	}
	if !loaded.PendingRestore || loaded.WindowCount() != 1 {
		t.Fatalf("loaded = %+v", loaded)
	}

	// Missing file with PendingOnly=true skips cleanly.
	missingReport, err := RestoreSavedLayout(nil, RestoreOptions{
		PendingOnly: true,
		LayoutPath:  filepath.Join(t.TempDir(), "missing.json"),
	})
	if err != nil || !missingReport.Skipped {
		t.Fatalf("missing pending restore = (%+v, %v), want skipped", missingReport, err)
	}

	// First pending restore runs and atomically clears pending_restore.
	sim := newFakeHyprland()
	opts := RestoreOptions{
		PendingOnly:  true,
		LayoutPath:   path,
		ReadyTimeout: time.Second,
		MapTimeout:   time.Second,
		PollInterval: time.Millisecond,
		Sleep:        func(time.Duration) {},
	}
	report, err := RestoreSavedLayout(sim.run, opts)
	if err != nil || report.Skipped || report.Restored != 1 {
		t.Fatalf("first pending restore = (%+v, %v)", report, err)
	}
	after, err := LoadLayout(path)
	if err != nil {
		t.Fatalf("LoadLayout after restore: %v", err)
	}
	if after.PendingRestore {
		t.Fatal("pending_restore should be cleared after first restore")
	}

	// Second pending restore must skip without invoking hyprctl.
	report2, err := RestoreSavedLayout(func(args ...string) ([]byte, error) {
		t.Fatalf("hyprctl called on non-pending restore: %v", args)
		return nil, nil
	}, opts)
	if err != nil || !report2.Skipped {
		t.Fatalf("second pending restore = (%+v, %v), want skipped", report2, err)
	}
}

// fakeHyprland simulates Hyprland clients and dwindle layout dispatches.
type fakeHyprland struct {
	clients       []layoutClientJSON
	dispatches    []string
	nextAddr      int
	focused       string
	activeWS      int
	preselect     string
	invertNext    bool
	wrongOrient   bool
	wrongWSFor    string
	spawnExtraWin bool
}

func newFakeHyprland() *fakeHyprland {
	return &fakeHyprland{nextAddr: 0x1000, activeWS: 1}
}

func (f *fakeHyprland) run(args ...string) ([]byte, error) {
	if len(args) == 0 {
		return nil, fmt.Errorf("empty hyprctl args")
	}
	switch args[0] {
	case "monitors":
		return []byte(`[{"id":0,"name":"eDP-1","width":1920,"height":1080}]`), nil
	case "clients":
		return json.Marshal(f.clients)
	case "dispatch":
		return f.handleDispatch(args[1:])
	default:
		return nil, fmt.Errorf("unexpected hyprctl %v", args)
	}
}

func (f *fakeHyprland) handleDispatch(args []string) ([]byte, error) {
	if len(args) != 1 || !strings.HasPrefix(args[0], "hl.dsp.") {
		return nil, fmt.Errorf("non-lua Hyprland 0.56 dispatch rejected: %v", args)
	}
	expr := args[0]
	f.dispatches = append(f.dispatches, expr)
	switch {
	case strings.HasPrefix(expr, `hl.dsp.focus({ workspace = "`):
		fmt.Sscanf(expr, `hl.dsp.focus({ workspace = "%d" })`, &f.activeWS)
	case strings.HasPrefix(expr, `hl.dsp.focus({ window = "address:`):
		addr := strings.TrimPrefix(expr, `hl.dsp.focus({ window = "address:`)
		f.focused = strings.TrimSuffix(addr, `" })`)
	case expr == `hl.dsp.layout("preselect r")`:
		f.preselect = "r"
	case expr == `hl.dsp.layout("preselect d")`:
		f.preselect = "d"
	case expr == `hl.dsp.layout("togglesplit")`:
		if n := len(f.clients); n >= 2 {
			a, b := &f.clients[n-2], &f.clients[n-1]
			if absInt(a.At[0]-b.At[0]) < absInt(a.At[1]-b.At[1]) {
				b.At = [2]int{a.At[0] + 640, a.At[1]}
			} else {
				b.At = [2]int{a.At[0], a.At[1] + 350}
			}
		}
	case expr == `hl.dsp.layout("swapsplit")`:
		if n := len(f.clients); n >= 2 {
			f.clients[n-2].At, f.clients[n-1].At = f.clients[n-1].At, f.clients[n-2].At
		}
	case strings.HasPrefix(expr, `hl.dsp.window.move({ workspace = "`):
		var ws int
		var addr string
		if _, err := fmt.Sscanf(expr, `hl.dsp.window.move({ workspace = "%d", follow = false, window = "address:%s`, &ws, &addr); err == nil {
			addr = strings.TrimSuffix(addr, `"`)
			for i := range f.clients {
				if f.clients[i].Address == addr {
					f.clients[i].Workspace.ID = ws
				}
			}
		}
	case strings.HasPrefix(expr, `hl.dsp.exec_cmd(`):
		f.spawnFromExec(expr)
	}
	return []byte("ok"), nil
}

func (f *fakeHyprland) spawnFromExec(spec string) {
	ws := f.activeWS
	if idx := strings.LastIndex(spec, `{ workspace = "`); idx >= 0 {
		fmt.Sscanf(spec[idx:], `{ workspace = "%d"`, &ws)
	}
	class := "omarchy-terminal"
	switch {
	case strings.Contains(spec, "google-chrome"):
		class = "google-chrome"
	case strings.Contains(spec, "zathura"):
		class = "org.pwmt.zathura"
	case strings.Contains(spec, "omarchy-tmux"):
		class = "omarchy-tmux"
	}
	if f.wrongWSFor != "" && class == f.wrongWSFor {
		ws = 9
		f.wrongWSFor = ""
	}
	f.nextAddr++
	addr := fmt.Sprintf("0x%x", f.nextAddr)

	at := [2]int{0, 26}
	if anchor := f.findClient(f.focused); anchor != nil && f.preselect != "" {
		dir := f.preselect
		if f.wrongOrient {
			if dir == "r" {
				dir = "d"
			} else {
				dir = "r"
			}
			f.wrongOrient = false
		}
		if dir == "r" {
			at = [2]int{anchor.At[0] + 640, anchor.At[1]}
			if f.invertNext {
				anchor.At[0] += 640
				at[0] -= 640
				f.invertNext = false
			}
		} else {
			at = [2]int{anchor.At[0], anchor.At[1] + 350}
		}
	}
	f.preselect = ""

	f.clients = append(f.clients, layoutClientJSON{
		Address:      addr,
		Mapped:       true,
		Workspace:    layoutWorkspaceJSON{ID: ws},
		At:           at,
		Size:         [2]int{640, 350},
		Class:        class,
		InitialClass: class,
	})

	if f.spawnExtraWin && class == "google-chrome" {
		f.spawnExtraWin = false
		f.nextAddr++
		f.clients = append(f.clients, layoutClientJSON{
			Address:      fmt.Sprintf("0x%x", f.nextAddr),
			Mapped:       true,
			Workspace:    layoutWorkspaceJSON{ID: 1},
			At:           [2]int{0, 26},
			Size:         [2]int{640, 694},
			Class:        "google-chrome",
			InitialClass: "google-chrome",
		})
	}
}

func (f *fakeHyprland) findClient(addr string) *layoutClientJSON {
	for i := range f.clients {
		if f.clients[i].Address == addr {
			return &f.clients[i]
		}
	}
	return nil
}

func TestRestoreLayoutLeftStackedExactPreorderAndFocus(t *testing.T) {
	// [(A / B) | C] with root ratio 1.2 on ws 1, plus a floating window and fullscreen on C.
	a := winRect("wA", 0, 26, 768, 347)
	b := winRect("wB", 0, 373, 768, 347)
	c := WindowSpec{
		ID: "wC", Kind: KindZathura, Class: "org.pwmt.zathura", WorkspaceID: 1,
		X: 768, Y: 26, W: 512, H: 694, Fullscreen: 2,
		Argv: []string{"zathura", "/home/ryan/Books/test.pdf"},
	}
	fl := WindowSpec{
		ID: "wF", Kind: KindTerminal, Class: "omarchy-terminal", WorkspaceID: 1,
		X: 120, Y: 140, W: 500, H: 360, Floating: true,
		Argv: []string{"alacritty", "--class=omarchy-terminal"},
	}

	snap := LayoutSnapshot{
		Version:         LayoutSnapshotVersion,
		ActiveWorkspace: 1,
		ActiveWindowID:  "wB",
		Workspaces: []WorkspaceLayout{
			{
				ID:       1,
				Name:     "1",
				Root:     BuildTileTree([]WindowSpec{a, b, c}),
				Floating: []WindowSpec{fl},
			},
		},
	}

	sim := newFakeHyprland()
	report, err := RestoreLayout(sim.run, snap, RestoreOptions{
		ReadyTimeout: time.Second,
		MapTimeout:   time.Second,
		PollInterval: time.Millisecond,
		Sleep:        func(time.Duration) {},
	})
	if err != nil {
		t.Fatalf("RestoreLayout: %v", err)
	}
	if report.Restored != 4 || len(report.Warnings) != 0 {
		t.Fatalf("report = %+v", report)
	}

	joined := strings.Join(sim.dispatches, "\n")
	for _, want := range []string{
		`hl.dsp.layout("preselect r")`,
		`hl.dsp.layout("splitratio exact 1.200")`,
		`hl.dsp.layout("preselect d")`,
		`hl.dsp.window.float({ action = "on", window = "address:`,
		`hl.dsp.window.resize({ x = 500, y = 360, relative = false, window = "address:`,
		`hl.dsp.window.move({ x = 120, y = 140, relative = false, window = "address:`,
		`hl.dsp.window.fullscreen({ mode = "fullscreen", action = "set", window = "address:`,
	} {
		if !strings.Contains(joined, want) {
			t.Fatalf("missing dispatch %q in:\n%s", want, joined)
		}
	}
	// Preselect r (root split) must occur before preselect d (left subtree split),
	// and fullscreen must occur after all splits are complete.
	idxR := strings.Index(joined, `hl.dsp.layout("preselect r")`)
	idxD := strings.Index(joined, `hl.dsp.layout("preselect d")`)
	idxFS := strings.Index(joined, `hl.dsp.window.fullscreen({ mode = "fullscreen"`)
	if !(idxR < idxD && idxD < idxFS) {
		t.Fatalf("wrong dispatch ordering (r=%d, d=%d, fs=%d):\n%s", idxR, idxD, idxFS, joined)
	}
	// Active focus at the very end should be wB (3rd spawned window = 0x1003).
	if sim.dispatches[len(sim.dispatches)-1] != `hl.dsp.focus({ window = "address:0x1003" })` {
		t.Fatalf("last dispatch = %q, want focus on wB (0x1003)", sim.dispatches[len(sim.dispatches)-1])
	}
}

func TestRestoreLayoutSelfHealingAndWrongWorkspaceRescue(t *testing.T) {
	a := winRect("wA", 0, 26, 640, 694)
	b := WindowSpec{
		ID: "wB", Kind: KindZathura, Class: "org.pwmt.zathura", WorkspaceID: 2,
		X: 640, Y: 26, W: 640, H: 694,
		Argv: []string{"zathura", "/tmp/a.pdf"},
	}
	snap := LayoutSnapshot{
		Version: LayoutSnapshotVersion,
		Workspaces: []WorkspaceLayout{
			{ID: 2, Name: "2", Root: BuildTileTree([]WindowSpec{a, b})},
		},
	}

	// Simulate app ignoring workspace rule + wrong orientation + inverted order.
	sim := newFakeHyprland()
	sim.wrongWSFor = "org.pwmt.zathura"
	sim.wrongOrient = true
	_, err := RestoreLayout(sim.run, snap, RestoreOptions{
		ReadyTimeout: time.Second,
		MapTimeout:   time.Second,
		PollInterval: time.Millisecond,
		Sleep:        func(time.Duration) {},
	})
	if err != nil {
		t.Fatalf("RestoreLayout: %v", err)
	}
	joined := strings.Join(sim.dispatches, "\n")
	if !strings.Contains(joined, `hl.dsp.window.move({ workspace = "2", follow = false, window = "address:`) {
		t.Fatalf("expected workspace move rescue in:\n%s", joined)
	}
	if !strings.Contains(joined, `hl.dsp.layout("togglesplit")`) {
		t.Fatalf("expected togglesplit self-heal in:\n%s", joined)
	}

	// Also verify swapsplit when order is inverted.
	sim2 := newFakeHyprland()
	sim2.invertNext = true
	_, err = RestoreLayout(sim2.run, snap, RestoreOptions{
		ReadyTimeout: time.Second,
		MapTimeout:   time.Second,
		PollInterval: time.Millisecond,
		Sleep:        func(time.Duration) {},
	})
	if err != nil {
		t.Fatalf("RestoreLayout swapsplit: %v", err)
	}
	if !strings.Contains(strings.Join(sim2.dispatches, "\n"), `hl.dsp.layout("swapsplit")`) {
		t.Fatalf("expected swapsplit self-heal in:\n%s", strings.Join(sim2.dispatches, "\n"))
	}
}

func TestRestoreLayoutSingleInstanceBrowserClaiming(t *testing.T) {
	b1 := WindowSpec{
		ID: "w1", Kind: KindBrowser, Class: "google-chrome", WorkspaceID: 1,
		X: 0, Y: 26, W: 1280, H: 694,
		Argv: []string{"google-chrome-stable", "--new-window", "https://example.com"},
	}
	b2 := WindowSpec{
		ID: "w2", Kind: KindBrowser, Class: "google-chrome", WorkspaceID: 2,
		X: 0, Y: 26, W: 1280, H: 694,
		Argv: []string{"google-chrome-stable", "--new-window"},
	}
	snap := LayoutSnapshot{
		Version: LayoutSnapshotVersion,
		Workspaces: []WorkspaceLayout{
			{ID: 1, Name: "1", Root: &TileNode{Window: &b1}},
			{ID: 2, Name: "2", Root: &TileNode{Window: &b2}},
		},
	}

	sim := newFakeHyprland()
	sim.spawnExtraWin = true // First Chrome launch spawns both windows on ws 1
	report, err := RestoreLayout(sim.run, snap, RestoreOptions{
		ReadyTimeout: time.Second,
		MapTimeout:   time.Second,
		PollInterval: time.Millisecond,
		Sleep:        func(time.Duration) {},
	})
	if err != nil {
		t.Fatalf("RestoreLayout: %v", err)
	}
	if report.Restored != 2 {
		t.Fatalf("restored = %d, want 2", report.Restored)
	}
	execCount := 0
	moved := false
	for _, d := range sim.dispatches {
		if strings.HasPrefix(d, "hl.dsp.exec_cmd(") {
			execCount++
		}
		if strings.HasPrefix(d, `hl.dsp.window.move({ workspace = "2", follow = false, window = "address:`) {
			moved = true
		}
	}
	if execCount != 1 {
		t.Fatalf("execCount = %d, want 1 (second browser window should be claimed)", execCount)
	}
	if !moved {
		t.Fatalf("expected claimed extra Chrome window to move to workspace 2; dispatches=%v", sim.dispatches)
	}
}
