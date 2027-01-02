package space

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Inspector abstracts host process, tmux, Chrome CDP, and .desktop lookups so
// layout snapshotting can be unit-tested deterministically without /proc or network (BD-8).
type Inspector interface {
	Cmdline(pid int) ([]string, error)
	Cwd(pid int) (string, error)
	Children(pid int) ([]int, error)
	TmuxClientSessions() (map[int]string, error)
	ChromeTabURLs() ([]string, error)
	DesktopExec(class, initialClass string) ([]string, error)
	HomeDir() string
}

// HostInspector reads live Linux /proc, tmux, Chrome CDP, and XDG .desktop entries.
type HostInspector struct {
	CDPURL string
}

func (h HostInspector) HomeDir() string {
	home, _ := os.UserHomeDir()
	return home
}

func (h HostInspector) Cmdline(pid int) ([]string, error) {
	raw, err := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid))
	if err != nil {
		return nil, err
	}
	parts := bytes.Split(bytes.TrimRight(raw, "\x00"), []byte{0})
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		out = append(out, string(p))
	}
	if len(out) == 1 && out[0] == "" {
		return nil, nil
	}
	return out, nil
}

func (h HostInspector) Cwd(pid int) (string, error) {
	return os.Readlink(fmt.Sprintf("/proc/%d/cwd", pid))
}

func (h HostInspector) Children(pid int) ([]int, error) {
	pattern := fmt.Sprintf("/proc/%d/task/*/children", pid)
	matches, _ := filepath.Glob(pattern)
	seen := map[int]bool{}
	var out []int
	for _, m := range matches {
		raw, err := os.ReadFile(m)
		if err != nil {
			continue
		}
		for _, tok := range strings.Fields(string(raw)) {
			if id, err := strconv.Atoi(tok); err == nil && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	sort.Ints(out)
	return out, nil
}

func (h HostInspector) TmuxClientSessions() (map[int]string, error) {
	out, err := exec.Command("tmux", "list-clients", "-F", "#{client_pid}\t#{session_name}").Output()
	if err != nil {
		return nil, err
	}
	res := map[int]string{}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		pidStr, name, ok := strings.Cut(sc.Text(), "\t")
		if !ok {
			continue
		}
		if pid, err := strconv.Atoi(strings.TrimSpace(pidStr)); err == nil && strings.TrimSpace(name) != "" {
			res[pid] = strings.TrimSpace(name)
		}
	}
	return res, nil
}

func (h HostInspector) ChromeTabURLs() ([]string, error) {
	url := h.CDPURL
	if url == "" {
		url = "http://127.0.0.1:9222/json/list"
	}
	client := &http.Client{Timeout: 800 * time.Millisecond}
	resp, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var targets []struct {
		Type string `json:"type"`
		URL  string `json:"url"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&targets); err != nil {
		return nil, err
	}
	var urls []string
	seen := map[string]bool{}
	for _, t := range targets {
		if t.Type != "page" || !isRestorableURL(t.URL) || seen[t.URL] {
			continue
		}
		seen[t.URL] = true
		urls = append(urls, t.URL)
	}
	return urls, nil
}

func isRestorableURL(u string) bool {
	return strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://")
}

func (h HostInspector) DesktopExec(class, initialClass string) ([]string, error) {
	home := h.HomeDir()
	dirs := []string{
		filepath.Join(home, ".local", "share", "applications"),
		"/usr/local/share/applications",
		"/usr/share/applications",
	}
	candidates := uniqueNonEmpty(strings.ToLower(class), strings.ToLower(initialClass))
	if len(candidates) == 0 {
		return nil, nil
	}
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".desktop") {
				continue
			}
			if argv := matchDesktopFile(filepath.Join(dir, entry.Name()), candidates); len(argv) > 0 {
				return argv, nil
			}
		}
	}
	return nil, nil
}

func matchDesktopFile(path string, candidates []string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	base := strings.ToLower(strings.TrimSuffix(filepath.Base(path), ".desktop"))
	var wmClass, execLine string
	inDesktopEntry := false
	sc := bufio.NewScanner(bytes.NewReader(raw))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "[") {
			inDesktopEntry = line == "[Desktop Entry]"
			continue
		}
		if !inDesktopEntry {
			continue
		}
		if v, ok := strings.CutPrefix(line, "StartupWMClass="); ok {
			wmClass = strings.ToLower(strings.TrimSpace(v))
		} else if v, ok := strings.CutPrefix(line, "Exec="); ok {
			execLine = strings.TrimSpace(v)
		}
	}
	if execLine == "" {
		return nil
	}
	matched := false
	for _, c := range candidates {
		if c == wmClass || c == base {
			matched = true
			break
		}
	}
	if !matched {
		return nil
	}
	return parseDesktopExec(execLine)
}

func parseDesktopExec(line string) []string {
	fields := splitShellFields(line)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		// Drop freedesktop field codes (%u, %U, %f, %F, %i, %c, %k).
		if len(f) == 2 && f[0] == '%' {
			continue
		}
		out = append(out, f)
	}
	return out
}

func splitShellFields(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote = r
		case r == ' ' || r == '\t':
			if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		default:
			cur.WriteRune(r)
		}
	}
	if cur.Len() > 0 {
		out = append(out, cur.String())
	}
	return out
}

func uniqueNonEmpty(vals ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range vals {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

type layoutWorkspaceJSON struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Monitor string `json:"monitor"`
}

type layoutClientJSON struct {
	Address        string              `json:"address"`
	Mapped         bool                `json:"mapped"`
	Hidden         bool                `json:"hidden"`
	At             [2]int              `json:"at"`
	Size           [2]int              `json:"size"`
	Workspace      layoutWorkspaceJSON `json:"workspace"`
	Floating       bool                `json:"floating"`
	Fullscreen     int                 `json:"fullscreen"`
	Class          string              `json:"class"`
	InitialClass   string              `json:"initialClass"`
	Title          string              `json:"title"`
	InitialTitle   string              `json:"initialTitle"`
	PID            int                 `json:"pid"`
	FocusHistoryID int                 `json:"focusHistoryID"`
}

type activeWorkspaceJSON struct {
	ID         int    `json:"id"`
	LastWindow string `json:"lastwindow"`
}

var ephemeralClasses = map[string]bool{
	"omarchy-launcher":                      true,
	"org.omarchy.crusade":                   true,
	"org.omarchy.musica":                    true,
	"org.omarchy.nlp":                       true,
	"org.omarchy.slack":                     true,
	"com.ryan.rec":                          true,
	"polkit-gnome-authentication-agent-1":   true,
	"hyprpolkitagent":                       true,
	"xdg-desktop-portal":                    true,
	"xdg-desktop-portal-gtk":                true,
	"xdg-desktop-portal-hyprland":           true,
}

func isEphemeralClient(c layoutClientJSON) bool {
	if !c.Mapped || c.Hidden || c.Workspace.ID <= 0 {
		return true
	}
	lc := strings.ToLower(strings.TrimSpace(c.Class))
	li := strings.ToLower(strings.TrimSpace(c.InitialClass))
	return ephemeralClasses[lc] || ephemeralClasses[li]
}

// SnapshotLayout queries live Hyprland workspaces, clients, and process trees,
// reconstructing every workspace's exact dwindle BSP tiling layout.
func SnapshotLayout(run Runner, insp Inspector, markPending bool, now time.Time) (LayoutSnapshot, error) {
	if insp == nil {
		insp = HostInspector{}
	}
	if now.IsZero() {
		now = time.Now().UTC()
	}
	wsRaw, err := query(run, "workspaces")
	if err != nil {
		return LayoutSnapshot{}, err
	}
	clientsRaw, err := query(run, "clients")
	if err != nil {
		return LayoutSnapshot{}, err
	}
	activeRaw, _ := query(run, "activeworkspace")

	return BuildLayoutSnapshot(wsRaw, clientsRaw, activeRaw, insp, markPending, now)
}

// BuildLayoutSnapshot converts raw hyprctl JSON replies and process inspection
// into a deterministic LayoutSnapshot.
func BuildLayoutSnapshot(wsRaw, clientsRaw, activeRaw []byte, insp Inspector, markPending bool, now time.Time) (LayoutSnapshot, error) {
	var workspaces []layoutWorkspaceJSON
	if err := decode("workspaces", wsRaw, &workspaces); err != nil {
		return LayoutSnapshot{}, err
	}
	var clients []layoutClientJSON
	if err := decode("clients", clientsRaw, &clients); err != nil {
		return LayoutSnapshot{}, err
	}
	var active activeWorkspaceJSON
	_ = json.Unmarshal(activeRaw, &active)

	wsMeta := map[int]layoutWorkspaceJSON{}
	for _, ws := range workspaces {
		if ws.ID > 0 {
			wsMeta[ws.ID] = ws
		}
	}

	tmuxClients, _ := insp.TmuxClientSessions()
	var chromeTabs []string
	chromeTabsLoaded := false
	loadChromeTabs := func() []string {
		if !chromeTabsLoaded {
			chromeTabsLoaded = true
			chromeTabs, _ = insp.ChromeTabURLs()
		}
		return chromeTabs
	}

	tiledByWS := map[int][]WindowSpec{}
	floatByWS := map[int][]WindowSpec{}
	addrToID := map[string]string{}
	browserTabsAssigned := false

	// Deterministic window ordering before assigning synthetic IDs.
	sort.Slice(clients, func(i, j int) bool {
		if clients[i].Workspace.ID != clients[j].Workspace.ID {
			return clients[i].Workspace.ID < clients[j].Workspace.ID
		}
		if clients[i].At[0] != clients[j].At[0] {
			return clients[i].At[0] < clients[j].At[0]
		}
		if clients[i].At[1] != clients[j].At[1] {
			return clients[i].At[1] < clients[j].At[1]
		}
		return clients[i].Address < clients[j].Address
	})

	seq := 0
	for _, c := range clients {
		if isEphemeralClient(c) {
			continue
		}
		seq++
		spec := buildWindowSpec(fmt.Sprintf("w%d", seq), c, insp, tmuxClients, &browserTabsAssigned, loadChromeTabs)
		if len(spec.Argv) == 0 && spec.Kind != KindBrowser && spec.Kind != KindTmux {
			continue
		}
		addrToID[c.Address] = spec.ID
		if c.Floating {
			floatByWS[c.Workspace.ID] = append(floatByWS[c.Workspace.ID], spec)
		} else {
			tiledByWS[c.Workspace.ID] = append(tiledByWS[c.Workspace.ID], spec)
		}
		if _, ok := wsMeta[c.Workspace.ID]; !ok {
			wsMeta[c.Workspace.ID] = c.Workspace
		}
	}

	wsIDs := make([]int, 0, len(wsMeta))
	for id := range wsMeta {
		if len(tiledByWS[id]) > 0 || len(floatByWS[id]) > 0 {
			wsIDs = append(wsIDs, id)
		}
	}
	sort.Ints(wsIDs)

	layouts := make([]WorkspaceLayout, 0, len(wsIDs))
	for _, id := range wsIDs {
		meta := wsMeta[id]
		name := meta.Name
		if name == "" {
			name = strconv.Itoa(id)
		}
		layouts = append(layouts, WorkspaceLayout{
			ID:       id,
			Name:     name,
			Monitor:  meta.Monitor,
			Root:     BuildTileTree(tiledByWS[id]),
			Floating: floatByWS[id],
		})
	}

	snap := LayoutSnapshot{
		Version:         LayoutSnapshotVersion,
		CapturedAt:      now.UTC(),
		PendingRestore:  markPending,
		ActiveWorkspace: active.ID,
		ActiveWindowID:  addrToID[active.LastWindow],
		Workspaces:      layouts,
	}
	return snap, nil
}

func buildWindowSpec(id string, c layoutClientJSON, insp Inspector, tmuxClients map[int]string, browserTabsAssigned *bool, loadChromeTabs func() []string) WindowSpec {
	spec := WindowSpec{
		ID:           id,
		Class:        c.Class,
		InitialClass: c.InitialClass,
		Title:        c.Title,
		WorkspaceID:  c.Workspace.ID,
		X:            c.At[0],
		Y:            c.At[1],
		W:            c.Size[0],
		H:            c.Size[1],
		Floating:     c.Floating,
		Fullscreen:   c.Fullscreen,
	}
	lc := strings.ToLower(strings.TrimSpace(c.Class))
	li := strings.ToLower(strings.TrimSpace(c.InitialClass))
	cmdline, _ := insp.Cmdline(c.PID)
	cwd, _ := insp.Cwd(c.PID)
	spec.Cwd = cwd

	switch {
	case lc == "omarchy-tmux" || li == "omarchy-tmux":
		populateTmuxSpec(&spec, c.PID, cmdline, insp, tmuxClients)
	case isTerminalClass(lc) || isTerminalClass(li):
		populateTerminalSpec(&spec, c, cmdline, insp)
	case isBrowserClass(lc) || isBrowserClass(li):
		populateBrowserSpec(&spec, lc, cmdline, browserTabsAssigned, loadChromeTabs)
	case lc == "org.pwmt.zathura" || li == "org.pwmt.zathura":
		spec.Kind = KindZathura
		spec.Argv = sanitizeZathuraArgv(cmdline, c.Title)
	case isChromeWebAppClass(lc) || isChromeWebAppClass(li):
		populateWebAppSpec(&spec, c, cmdline, insp)
	default:
		populateGenericSpec(&spec, c, cmdline, insp)
	}
	return spec
}

func isTerminalClass(c string) bool {
	switch c {
	case "omarchy-terminal", "alacritty", "foot", "kitty", "com.mitchellh.ghostty", "ghostty":
		return true
	default:
		return false
	}
}

func isBrowserClass(c string) bool {
	switch c {
	case "google-chrome", "chromium", "chromium-browser", "brave-browser", "firefox", "zen":
		return true
	default:
		return false
	}
}

func isChromeWebAppClass(c string) bool {
	return (strings.HasPrefix(c, "chrome-") || strings.HasPrefix(c, "chromium-")) && strings.Contains(c, "-")
}

func populateTmuxSpec(spec *WindowSpec, pid int, cmdline []string, insp Inspector, tmuxClients map[int]string) {
	spec.Kind = KindTmux
	session := extractTmuxSession(pid, cmdline, insp, tmuxClients)
	if session == "" {
		session = "super"
	}
	spec.TmuxSession = session
	home := insp.HomeDir()
	if home == "" {
		home = spec.Cwd
	}
	spec.Cwd = home
	spec.Argv = []string{
		"alacritty",
		"--class=omarchy-tmux",
		"--title=TMUX",
		"--working-directory=" + home,
		"-e", "bash", "-lc",
		`exec "$HOME/.local/bin/mf" attach session "$1"`,
		"bash", session,
	}
}

func extractTmuxSession(rootPID int, rootCmdline []string, insp Inspector, tmuxClients map[int]string) string {
	// Walk descendants (up to depth 4) looking for live tmux client PID or `tmux attach-session -t ...`.
	queue := []int{rootPID}
	visited := map[int]bool{rootPID: true}
	for depth := 0; depth < 4 && len(queue) > 0; depth++ {
		var next []int
		for _, pid := range queue {
			if name, ok := tmuxClients[pid]; ok && name != "" {
				return name
			}
			args := rootCmdline
			if pid != rootPID {
				args, _ = insp.Cmdline(pid)
			}
			if name := parseTmuxAttachArg(args); name != "" {
				return name
			}
			children, _ := insp.Children(pid)
			for _, cp := range children {
				if !visited[cp] {
					visited[cp] = true
					next = append(next, cp)
				}
			}
		}
		queue = next
	}
	return ""
}

func parseTmuxAttachArg(args []string) string {
	if len(args) == 0 {
		return ""
	}
	base := filepath.Base(args[0])
	if base == "tmux" {
		for i := 1; i < len(args)-1; i++ {
			if args[i] == "-t" {
				return strings.TrimPrefix(strings.TrimSpace(args[i+1]), "=")
			}
		}
	}
	// Match `bash -lc "... tmux attach-session ..." bash <session>` wrapper used by omarchy-tmux.
	for i := 0; i < len(args)-2; i++ {
		if strings.Contains(args[i], "tmux attach-session") {
			return strings.TrimPrefix(strings.TrimSpace(args[len(args)-1]), "=")
		}
	}
	return ""
}

func populateTerminalSpec(spec *WindowSpec, c layoutClientJSON, cmdline []string, insp Inspector) {
	spec.Kind = KindTerminal
	childCwd, safeCmd := inspectTerminalChildren(c.PID, insp)
	if childCwd != "" {
		spec.Cwd = childCwd
	}
	if spec.Cwd == "" {
		spec.Cwd = insp.HomeDir()
	}
	// Preserve explicit `-e` launch commands (e.g. dedicated TUI windows).
	if eIdx := indexOf(cmdline, "-e"); eIdx >= 0 && eIdx+1 < len(cmdline) {
		spec.Argv = rebuildTerminalWithExec(cmdline, spec.Cwd, cmdline[eIdx+1:])
		return
	}
	if len(safeCmd) > 0 {
		// Reopen safe idempotent interactive TUI viewers inside a shell so quitting leaves a shell.
		execArgs := append([]string{"bash", "-lc", `"$@"; exec "${SHELL:-/bin/bash}"`, "bash"}, safeCmd...)
		spec.Argv = rebuildTerminalWithExec(cmdline, spec.Cwd, execArgs)
		return
	}
	spec.Argv = rebuildPlainTerminal(cmdline, c.Class, c.InitialTitle, spec.Cwd)
}

func inspectTerminalChildren(termPID int, insp Inspector) (cwd string, safeCmd []string) {
	children, _ := insp.Children(termPID)
	for _, cpid := range children {
		if d, err := insp.Cwd(cpid); err == nil && d != "" {
			cwd = d
		}
		gchildren, _ := insp.Children(cpid)
		for _, gpid := range gchildren {
			gcmd, _ := insp.Cmdline(gpid)
			if isSafeRestorableTUI(gcmd) {
				if gd, err := insp.Cwd(gpid); err == nil && gd != "" {
					cwd = gd
				}
				return cwd, gcmd
			}
		}
	}
	return cwd, nil
}

func isSafeRestorableTUI(args []string) bool {
	if len(args) == 0 {
		return false
	}
	base := filepath.Base(args[0])
	switch base {
	case "btop", "htop", "lazygit", "ncdu", "yazi", "ranger":
		return true
	case "mf":
		if len(args) >= 2 && (args[1] == "cp" || args[1] == "cockpit" || args[1] == "c3po" || args[1] == "r3x") {
			return true
		}
	}
	return false
}

func rebuildTerminalWithExec(cmdline []string, cwd string, execArgs []string) []string {
	bin := "alacritty"
	if len(cmdline) > 0 && cmdline[0] != "" {
		bin = cmdline[0]
	}
	base := filepath.Base(bin)
	switch base {
	case "alacritty":
		out := []string{bin}
		for _, a := range cmdline[1:] {
			if a == "-e" {
				break
			}
			if strings.HasPrefix(a, "--working-directory") {
				continue
			}
			out = append(out, a)
		}
		if cwd != "" {
			out = append(out, "--working-directory="+cwd)
		}
		out = append(out, "-e")
		return append(out, execArgs...)
	case "foot":
		out := []string{bin}
		if cwd != "" {
			out = append(out, "--working-directory="+cwd)
		}
		return append(out, execArgs...)
	default:
		out := []string{bin}
		return append(out, execArgs...)
	}
}

func rebuildPlainTerminal(cmdline []string, class, title, cwd string) []string {
	bin := "alacritty"
	if len(cmdline) > 0 && cmdline[0] != "" {
		bin = cmdline[0]
	}
	base := filepath.Base(bin)
	switch base {
	case "alacritty":
		out := []string{bin}
		if class != "" {
			out = append(out, "--class="+class)
		}
		if title != "" {
			out = append(out, "--title="+title)
		}
		if cwd != "" {
			out = append(out, "--working-directory="+cwd)
		}
		return out
	case "foot":
		out := []string{bin}
		if cwd != "" {
			out = append(out, "--working-directory="+cwd)
		}
		return out
	case "kitty":
		out := []string{bin}
		if cwd != "" {
			out = append(out, "--directory="+cwd)
		}
		return out
	default:
		return []string{bin}
	}
}

func populateBrowserSpec(spec *WindowSpec, lc string, cmdline []string, tabsAssigned *bool, loadChromeTabs func() []string) {
	spec.Kind = KindBrowser
	switch lc {
	case "google-chrome", "chromium", "chromium-browser":
		bin := "/usr/bin/google-chrome-stable"
		if lc != "google-chrome" {
			bin = lc
		}
		var tabs []string
		if !*tabsAssigned {
			*tabsAssigned = true
			tabs = loadChromeTabs()
			spec.Tabs = tabs
		}
		argv := []string{bin, "--new-window"}
		if len(tabs) > 0 {
			argv = append(argv, tabs...)
		} else {
			argv = append(argv, "about:blank")
		}
		spec.Argv = argv
	default:
		if len(cmdline) > 0 {
			spec.Argv = []string{cmdline[0]}
		} else {
			spec.Argv = []string{lc}
		}
	}
}

func sanitizeZathuraArgv(cmdline []string, title string) []string {
	if len(cmdline) >= 2 {
		return append([]string(nil), cmdline...)
	}
	if title != "" {
		return []string{"/usr/bin/zathura", title}
	}
	return []string{"/usr/bin/zathura"}
}

func populateWebAppSpec(spec *WindowSpec, c layoutClientJSON, cmdline []string, insp Inspector) {
	spec.Kind = KindWebApp
	for _, a := range cmdline {
		if strings.HasPrefix(a, "--app=") {
			spec.Argv = []string{"/usr/bin/google-chrome-stable", a}
			return
		}
	}
	if argv, err := insp.DesktopExec(c.Class, c.InitialClass); err == nil && len(argv) > 0 {
		spec.Argv = argv
	}
}

func populateGenericSpec(spec *WindowSpec, c layoutClientJSON, cmdline []string, insp Inspector) {
	spec.Kind = KindGeneric
	if len(cmdline) > 0 && cmdline[0] != "" {
		spec.Argv = append([]string(nil), cmdline...)
		return
	}
	if argv, err := insp.DesktopExec(c.Class, c.InitialClass); err == nil && len(argv) > 0 {
		spec.Argv = argv
	}
}

func indexOf(slice []string, target string) int {
	for i, s := range slice {
		if s == target {
			return i
		}
	}
	return -1
}
