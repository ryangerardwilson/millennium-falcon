package space

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// SplitDir is the Hyprland dwindle split orientation of a TileNode.
type SplitDir string

const (
	// SplitHorizontal places First to the left of Second (preselect r).
	SplitHorizontal SplitDir = "horizontal"
	// SplitVertical places First above Second (preselect d).
	SplitVertical SplitDir = "vertical"
)

// WindowKind classifies how a captured Hyprland window is restored.
type WindowKind string

const (
	KindTmux     WindowKind = "tmux"
	KindTerminal WindowKind = "terminal"
	KindBrowser  WindowKind = "browser"
	KindZathura  WindowKind = "zathura"
	KindWebApp   WindowKind = "webapp"
	KindGeneric  WindowKind = "generic"
)

// LayoutSnapshotVersion is the on-disk schema version for workspace-layout.json.
const LayoutSnapshotVersion = 1

// LayoutSnapshot is the persisted Hyprland workspace tiling layout written
// before mf reboot / mf shutdown (or mf space snapshot) and replayed on login.
type LayoutSnapshot struct {
	Version         int               `json:"version"`
	CapturedAt      time.Time         `json:"captured_at"`
	PendingRestore  bool              `json:"pending_restore"`
	ActiveWorkspace int               `json:"active_workspace,omitempty"`
	ActiveWindowID  string            `json:"active_window_id,omitempty"`
	Workspaces      []WorkspaceLayout `json:"workspaces"`
}

// WorkspaceLayout describes one normal Hyprland workspace's exact tiled BSP
// tree and any floating windows.
type WorkspaceLayout struct {
	ID       int          `json:"id"`
	Name     string       `json:"name"`
	Monitor  string       `json:"monitor,omitempty"`
	Root     *TileNode    `json:"root,omitempty"`
	Floating []WindowSpec `json:"floating,omitempty"`
}

// TileNode is one node in a workspace's dwindle binary space partition tree.
// Either Window is non-nil (leaf) or First and Second are non-nil (internal split).
type TileNode struct {
	Split  SplitDir    `json:"split,omitempty"`
	Ratio  float64     `json:"ratio,omitempty"`
	First  *TileNode   `json:"first,omitempty"`
	Second *TileNode   `json:"second,omitempty"`
	Window *WindowSpec `json:"window,omitempty"`
}

// WindowSpec captures a window's identity, original geometry, and deterministic
// relaunch recipe.
type WindowSpec struct {
	ID           string     `json:"id"`
	Kind         WindowKind `json:"kind"`
	Class        string     `json:"class"`
	InitialClass string     `json:"initial_class,omitempty"`
	Title        string     `json:"title,omitempty"`
	WorkspaceID  int        `json:"workspace_id"`
	X            int        `json:"x"`
	Y            int        `json:"y"`
	W            int        `json:"w"`
	H            int        `json:"h"`
	Floating     bool       `json:"floating,omitempty"`
	Fullscreen   int        `json:"fullscreen,omitempty"`
	Argv         []string   `json:"argv,omitempty"`
	Cwd          string     `json:"cwd,omitempty"`
	TmuxSession  string     `json:"tmux_session,omitempty"`
	Tabs         []string   `json:"tabs,omitempty"`
}

// FirstLeaf returns the leftmost/topmost leaf window of n, used as the
// Hyprland dwindle preselect anchor during preorder replay.
func (n *TileNode) FirstLeaf() *WindowSpec {
	if n == nil {
		return nil
	}
	if n.Window != nil {
		return n.Window
	}
	if n.First != nil {
		return n.First.FirstLeaf()
	}
	return n.Second.FirstLeaf()
}

// WindowCount counts every tiled and floating window recorded in the snapshot.
func (s LayoutSnapshot) WindowCount() int {
	total := 0
	for _, ws := range s.Workspaces {
		total += countTileLeaves(ws.Root) + len(ws.Floating)
	}
	return total
}

func countTileLeaves(n *TileNode) int {
	if n == nil {
		return 0
	}
	if n.Window != nil {
		return 1
	}
	return countTileLeaves(n.First) + countTileLeaves(n.Second)
}

// LayoutPath returns the persistent workspace layout file path.
// Override with MF_SPACE_LAYOUT_FILE or MF_ROOT.
func LayoutPath() string {
	if override := strings.TrimSpace(os.Getenv("MF_SPACE_LAYOUT_FILE")); override != "" {
		return override
	}
	if root := strings.TrimSpace(os.Getenv("MF_ROOT")); root != "" {
		return filepath.Join(root, "state", "workspace-layout.json")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".mf", "state", "workspace-layout.json")
	}
	return filepath.Join(home, ".mf", "state", "workspace-layout.json")
}

// SaveLayout atomically writes snap to path with mode 0600.
func SaveLayout(path string, snap LayoutSnapshot) error {
	if snap.Version == 0 {
		snap.Version = LayoutSnapshotVersion
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create layout directory %s: %w", dir, err)
	}
	raw, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return fmt.Errorf("encode layout snapshot: %w", err)
	}
	raw = append(raw, '\n')
	tmp, err := os.CreateTemp(dir, ".workspace-layout-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp layout file: %w", err)
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("write temp layout file: %w", err)
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("chmod temp layout file: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpPath)
		return fmt.Errorf("sync temp layout file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("close temp layout file: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("rename layout file %s: %w", path, err)
	}
	return nil
}

// LoadLayout reads and decodes a saved workspace layout snapshot.
func LoadLayout(path string) (LayoutSnapshot, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return LayoutSnapshot{}, err
	}
	var snap LayoutSnapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		return LayoutSnapshot{}, fmt.Errorf("decode layout %s: %w", path, err)
	}
	return snap, nil
}

// ClearPending marks pending_restore=false atomically on disk when path exists.
func ClearPending(path string) error {
	snap, err := LoadLayout(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if !snap.PendingRestore {
		return nil
	}
	snap.PendingRestore = false
	return SaveLayout(path, snap)
}

// BuildTileTree reconstructs the exact Hyprland dwindle BSP tree from a slice
// of tiled window rectangles on one workspace.
func BuildTileTree(windows []WindowSpec) *TileNode {
	if len(windows) == 0 {
		return nil
	}
	cp := append([]WindowSpec(nil), windows...)
	sort.Slice(cp, func(i, j int) bool {
		if cp[i].X != cp[j].X {
			return cp[i].X < cp[j].X
		}
		if cp[i].Y != cp[j].Y {
			return cp[i].Y < cp[j].Y
		}
		return cp[i].ID < cp[j].ID
	})
	return buildTileRecursive(cp)
}

func buildTileRecursive(wins []WindowSpec) *TileNode {
	if len(wins) == 1 {
		w := wins[0]
		return &TileNode{Window: &w}
	}
	minX, maxX, minY, maxY := boundingBox(wins)
	if left, right, ratio, ok := findHorizontalSplit(wins, minX, maxX); ok {
		return &TileNode{
			Split:  SplitHorizontal,
			Ratio:  ratio,
			First:  buildTileRecursive(left),
			Second: buildTileRecursive(right),
		}
	}
	if top, bottom, ratio, ok := findVerticalSplit(wins, minY, maxY); ok {
		return &TileNode{
			Split:  SplitVertical,
			Ratio:  ratio,
			First:  buildTileRecursive(top),
			Second: buildTileRecursive(bottom),
		}
	}
	return fallbackSplit(wins, maxX-minX >= maxY-minY)
}

func boundingBox(wins []WindowSpec) (minX, maxX, minY, maxY int) {
	minX, minY = wins[0].X, wins[0].Y
	maxX, maxY = wins[0].X+wins[0].W, wins[0].Y+wins[0].H
	for _, w := range wins[1:] {
		if w.X < minX {
			minX = w.X
		}
		if w.Y < minY {
			minY = w.Y
		}
		if r := w.X + w.W; r > maxX {
			maxX = r
		}
		if b := w.Y + w.H; b > maxY {
			maxY = b
		}
	}
	return minX, maxX, minY, maxY
}

// findHorizontalSplit searches for a clean vertical guillotine line (Left | Right)
// separating wins into two non-empty subsets with tolerance for Hyprland gaps.
func findHorizontalSplit(wins []WindowSpec, minX, maxX int) (left, right []WindowSpec, ratio float64, ok bool) {
	const gapTolerance = 28
	edges := uniqueSortedRightEdges(wins)
	for _, edge := range edges {
		var l, r []WindowSpec
		maxLeft := minX
		minRight := maxX
		clean := true
		for _, w := range wins {
			we := w.X + w.W
			switch {
			case we <= edge+gapTolerance:
				l = append(l, w)
				if we > maxLeft {
					maxLeft = we
				}
			case w.X >= edge-gapTolerance:
				r = append(r, w)
				if w.X < minRight {
					minRight = w.X
				}
			default:
				clean = false
			}
		}
		if clean && len(l) > 0 && len(r) > 0 && maxLeft <= minRight+gapTolerance {
			mid := float64(maxLeft+minRight) / 2.0
			return l, r, computeSplitRatio(mid-float64(minX), float64(maxX-minX)), true
		}
	}
	return nil, nil, 0, false
}

// findVerticalSplit searches for a clean horizontal guillotine line (Top / Bottom).
func findVerticalSplit(wins []WindowSpec, minY, maxY int) (top, bottom []WindowSpec, ratio float64, ok bool) {
	const gapTolerance = 28
	edges := uniqueSortedBottomEdges(wins)
	for _, edge := range edges {
		var t, b []WindowSpec
		maxTop := minY
		minBot := maxY
		clean := true
		for _, w := range wins {
			we := w.Y + w.H
			switch {
			case we <= edge+gapTolerance:
				t = append(t, w)
				if we > maxTop {
					maxTop = we
				}
			case w.Y >= edge-gapTolerance:
				b = append(b, w)
				if w.Y < minBot {
					minBot = w.Y
				}
			default:
				clean = false
			}
		}
		if clean && len(t) > 0 && len(b) > 0 && maxTop <= minBot+gapTolerance {
			mid := float64(maxTop+minBot) / 2.0
			return t, b, computeSplitRatio(mid-float64(minY), float64(maxY-minY)), true
		}
	}
	return nil, nil, 0, false
}

func uniqueSortedRightEdges(wins []WindowSpec) []int {
	edges := make([]int, 0, len(wins))
	for _, w := range wins {
		edges = append(edges, w.X+w.W)
	}
	sort.Ints(edges)
	return dedupInts(edges)
}

func uniqueSortedBottomEdges(wins []WindowSpec) []int {
	edges := make([]int, 0, len(wins))
	for _, w := range wins {
		edges = append(edges, w.Y+w.H)
	}
	sort.Ints(edges)
	return dedupInts(edges)
}

func dedupInts(in []int) []int {
	if len(in) == 0 {
		return nil
	}
	out := []int{in[0]}
	for _, v := range in[1:] {
		if v != out[len(out)-1] {
			out = append(out, v)
		}
	}
	return out
}

func fallbackSplit(wins []WindowSpec, horizontal bool) *TileNode {
	dir := SplitVertical
	if horizontal {
		dir = SplitHorizontal
		sort.Slice(wins, func(i, j int) bool { return wins[i].X < wins[j].X })
	} else {
		sort.Slice(wins, func(i, j int) bool { return wins[i].Y < wins[j].Y })
	}
	mid := len(wins) / 2
	return &TileNode{
		Split:  dir,
		Ratio:  1.0,
		First:  buildTileRecursive(wins[:mid]),
		Second: buildTileRecursive(wins[mid:]),
	}
}

// computeSplitRatio maps firstSpan/totalSpan in (0, 1) to Hyprland's splitratio
// scale [0.2, 1.8] where 1.0 is an exact 50/50 split.
func computeSplitRatio(firstSpan, totalSpan float64) float64 {
	if totalSpan <= 0 {
		return 1.0
	}
	r := 2.0 * (firstSpan / totalSpan)
	r = math.Max(0.2, math.Min(1.8, r))
	return math.Round(r*1000) / 1000
}
