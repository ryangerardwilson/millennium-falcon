package clean

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const Usage = "tesseract clean plan | tesseract clean run | tesseract clean disk | tesseract clean status"

type config struct {
	PlanOnly    bool     `json:"plan_only"`
	Accept      []string `json:"accept"`
	FreeTargetG int      `json:"free_target_gb"`
	FreeFloorG  int      `json:"free_floor_gb"`
	KeepDays    int      `json:"keep_days"`
	Grok        bool     `json:"grok"`
}

type item struct {
	Path   string `json:"path"`
	Class  string `json:"class"`
	Bytes  int64  `json:"bytes"`
	Reason string `json:"reason"`
}

type plan struct {
	FreeBytes int64  `json:"free_bytes"`
	Items     []item `json:"items"`
}

type status struct {
	Running   bool   `json:"running"`
	StartedAt string `json:"started_at"`
}

func Run(args []string, out io.Writer, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, Usage)
		return 2
	}
	var err error
	switch args[0] {
	case "plan":
		err = writePlan(out, false)
	case "run", "disk":
		err = writePlan(out, true)
	case "status":
		err = writeStatus(out)
	default:
		fmt.Fprintln(errOut, Usage)
		return 2
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func home() string { return os.Getenv("HOME") }

func configPath() string {
	return filepath.Join(home(), ".tesseract", "config", "clean.json")
}

func stateDir() string {
	return filepath.Join(home(), ".tesseract", "state", "clean")
}

func loadConfig() config {
	cfg := config{Accept: []string{"cache", "sessions"}, FreeTargetG: 120, FreeFloorG: 80, KeepDays: 7}
	body, err := os.ReadFile(configPath())
	if err != nil {
		return cfg
	}
	_ = json.Unmarshal(body, &cfg)
	if cfg.KeepDays <= 0 {
		cfg.KeepDays = 7
	}
	if len(cfg.Accept) == 0 {
		cfg.Accept = []string{"cache", "sessions"}
	}
	return cfg
}

func cacheRoots() []string {
	h := home()
	return []string{
		filepath.Join(h, ".bun", "install", "cache"),
		filepath.Join(h, ".local", "share", "pnpm", "store"),
		filepath.Join(h, ".npm"),
		filepath.Join(h, ".cache", "uv"),
		filepath.Join(h, ".cache", "go-build"),
		filepath.Join(h, ".gradle", "caches"),
		filepath.Join(h, ".cache", "yay"),
		filepath.Join(h, ".cache", "ms-playwright"),
	}
}

func sessionRoots() []string {
	h := home()
	return []string{
		filepath.Join(h, ".local", "state", "k2so", "harness", "sessions"),
		filepath.Join(h, ".local", "state", "c3po", "harness", "sessions"),
	}
}

func writeStatus(out io.Writer) error {
	st := readStatus()
	if !st.Running {
		fmt.Fprintln(out, "the cleaner is idle")
		return nil
	}
	fmt.Fprintf(out, "the cleaner is running since %s\n", st.StartedAt)
	return nil
}

func readStatus() status {
	body, err := os.ReadFile(filepath.Join(stateDir(), "status.json"))
	if err != nil {
		return status{}
	}
	var st status
	_ = json.Unmarshal(body, &st)
	return st
}

func writePlan(out io.Writer, act bool) error {
	if err := os.MkdirAll(stateDir(), 0o700); err != nil {
		return err
	}
	lock, err := os.OpenFile(filepath.Join(stateDir(), "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close()
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return fmt.Errorf("a clean run is already going")
	}
	defer syscall.Flock(int(lock.Fd()), syscall.LOCK_UN)
	started := time.Now().UTC().Format(time.RFC3339)
	if err := saveStatus(status{Running: true, StartedAt: started}); err != nil {
		return err
	}
	defer saveStatus(status{})
	cfg := loadConfig()
	built := buildPlan(cfg)
	body, err := json.MarshalIndent(built, "", "  ")
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(stateDir(), "plan.json"), append(body, '\n'), 0o600); err != nil {
		return err
	}
	removed := int64(0)
	if act {
		removed = applyPlan(cfg, built)
	}
	if cfg.Grok {
		review(built)
	}
	fmt.Fprintf(out, "clean plan: items=%d free=%d removed=%d\n", len(built.Items), built.FreeBytes, removed)
	return nil
}

func saveStatus(st status) error {
	body, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(stateDir(), "status.json"), append(body, '\n'), 0o600)
}

func buildPlan(cfg config) plan {
	built := plan{FreeBytes: freeBytes()}
	cutoff := time.Now().Add(-time.Duration(cfg.KeepDays) * 24 * time.Hour)
	for _, root := range cacheRoots() {
		built.Items = append(built.Items, oldFiles(root, "cache", cutoff)...)
	}
	sessionCut := time.Now().Add(-30 * 24 * time.Hour)
	for _, root := range sessionRoots() {
		built.Items = append(built.Items, oldSessions(root, sessionCut)...)
	}
	return built
}

func freeBytes() int64 {
	var st syscall.Statfs_t
	if err := syscall.Statfs(home(), &st); err != nil {
		return 0
	}
	return int64(st.Bavail) * int64(st.Bsize)
}

func oldFiles(root, class string, cutoff time.Time) []item {
	var bytes int64
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return nil
		}
		if info.Mode()&os.ModeSymlink != 0 || !inside(root, path) || info.ModTime().After(cutoff) {
			return nil
		}
		bytes += info.Size()
		return nil
	})
	if bytes == 0 {
		return nil
	}
	return []item{{Path: root, Class: class, Bytes: bytes, Reason: "files older than the keep window"}}
}

func oldSessions(root string, cutoff time.Time) []item {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var items []item
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		info, err := entry.Info()
		if err != nil || !entry.IsDir() || info.ModTime().After(cutoff) || busy(path) {
			continue
		}
		items = append(items, item{Path: path, Class: "sessions", Bytes: dirBytes(path), Reason: "ended session unused for 30 days"})
	}
	return items
}

func inside(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}

func dirBytes(root string) int64 {
	var total int64
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err == nil && info.Mode().IsRegular() {
			total += info.Size()
		}
		return nil
	})
	return total
}

func busy(path string) bool {
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return true
	}
	for _, entry := range entries {
		cwd, err := os.Readlink(filepath.Join("/proc", entry.Name(), "cwd"))
		if err == nil && (cwd == path || strings.HasPrefix(cwd, path+string(os.PathSeparator))) {
			return true
		}
	}
	return false
}

func accepted(cfg config, class string) bool {
	if cfg.PlanOnly {
		return false
	}
	for _, name := range cfg.Accept {
		if name == class {
			return true
		}
	}
	return false
}

func applyPlan(cfg config, built plan) int64 {
	var removed int64
	for _, it := range built.Items {
		if !accepted(cfg, it.Class) || !stillSame(it) {
			continue
		}
		if it.Class == "sessions" {
			if retireSession(it.Path) {
				removed += it.Bytes
			}
			continue
		}
		removed += removeOld(it.Path, time.Now().Add(-time.Duration(cfg.KeepDays)*24*time.Hour))
	}
	return removed
}

func stillSame(it item) bool {
	info, err := os.Lstat(it.Path)
	if err != nil || info.Mode()&os.ModeSymlink != 0 {
		return false
	}
	if it.Class == "sessions" {
		return info.IsDir() && !busy(it.Path)
	}
	if !info.IsDir() {
		return false
	}
	cutoff := time.Now().Add(-time.Duration(loadConfig().KeepDays) * 24 * time.Hour)
	planned := oldFiles(it.Path, it.Class, cutoff)
	return len(planned) == 1 && planned[0].Bytes == it.Bytes
}

func removeOld(root string, cutoff time.Time) int64 {
	var removed int64
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !inside(root, path) || info.ModTime().After(cutoff) || busy(path) {
			return nil
		}
		if os.Remove(path) == nil {
			removed += info.Size()
		}
		return nil
	})
	return removed
}

func retireSession(path string) bool {
	work := filepath.Join(path, "worktree")
	if _, err := os.Stat(filepath.Join(work, ".git")); err == nil {
		cmd := exec.Command("git", "-C", work, "worktree", "remove", work)
		if err := cmd.Run(); err != nil {
			return false
		}
	}
	return trash(path)
}

func trash(path string) bool {
	if _, err := exec.LookPath("gio"); err != nil {
		return false
	}
	return exec.Command("gio", "trash", path).Run() == nil
}

func review(built plan) {
	if _, err := exec.LookPath("grok"); err != nil {
		return
	}
	body, _ := json.Marshal(built)
	prompt := "Review this disk-clean plan. Name any path that should stay. Do not delete anything.\n" + string(body)
	cmd := exec.Command("grok", "-p", prompt, "--permission-mode", "plan", "--disable-web-search")
	out, err := cmd.Output()
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(stateDir(), "review.txt"), out, 0o600)
}
