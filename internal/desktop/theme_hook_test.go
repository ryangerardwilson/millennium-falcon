package desktop

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

func TestThemeHookClearsTmuxWindowAndPaneBackgrounds(t *testing.T) {
	if _, err := exec.LookPath("tmux"); err != nil {
		t.Skip("tmux is not installed")
	}
	hook, err := filepath.Abs(filepath.Join("..", "..", "theme", "hooks", "tesseract-theme"))
	if err != nil {
		t.Fatal(err)
	}
	home := t.TempDir()
	tmuxTmp := t.TempDir()
	env := tmuxTestEnv(home, tmuxTmp)

	runTmux(t, env, "-f", "/dev/null", "new-session", "-d", "-s", "work", "-x", "40", "-y", "6", "sleep 30")
	t.Cleanup(func() {
		_ = execTmux(env, "kill-server").Run()
	})
	runTmux(t, env, "set-option", "-g", "status", "off")
	runTmux(t, env, "split-window", "-h", "-t", "work", "sleep 30")

	// Simulate omarchy-theme-set-tmux: opaque window styles + OSC 11 #000000 on every pane PTY.
	runTmux(t, env, "set-option", "-g", "window-style", "fg=#ffffff,bg=#000000")
	runTmux(t, env, "set-option", "-g", "window-active-style", "fg=#ffffff,bg=#000000")
	ttys := strings.Fields(runTmux(t, env, "list-panes", "-a", "-F", "#{pane_tty}"))
	if len(ttys) != 2 {
		t.Fatalf("pane count = %d, want 2 (%v)", len(ttys), ttys)
	}
	for _, tty := range ttys {
		if err := os.WriteFile(tty, []byte("\x1b]11;#000000\x07"), 0); err != nil {
			t.Fatalf("write OSC 11 to %s: %v", tty, err)
		}
	}
	waitForPaneBg(t, env, "#000000")

	beforeBytes := captureTmuxAttach(t, env, "work")
	if !bytes.Contains(beforeBytes, []byte("\x1b[48;2;0;0;0m")) {
		t.Fatalf("expected poisoned tmux pane to emit explicit #000000 bg, got %q", beforeBytes)
	}

	// Non-tesseract theme must be ignored.
	runHook(t, env, hook, "tokyo-night")
	if got := strings.TrimSpace(runTmux(t, env, "show-options", "-gv", "window-style")); got != "fg=#ffffff,bg=#000000" {
		t.Fatalf("other theme changed window-style to %q", got)
	}
	assertPaneBgs(t, env, "#000000")

	// Tesseract theme hook must restore bg=default for window-style, window-active-style, and pane_bg.
	runHook(t, env, hook, "tesseract")
	for _, opt := range []string{"window-style", "window-active-style"} {
		if got := strings.TrimSpace(runTmux(t, env, "show-options", "-gv", opt)); got != "fg=#ffffff,bg=default" {
			t.Fatalf("%s = %q, want fg=#ffffff,bg=default", opt, got)
		}
	}
	assertPaneBgs(t, env, "default")

	afterBytes := captureTmuxAttach(t, env, "work")
	if bytes.Contains(afterBytes, []byte("\x1b[48;2;0;0;0m")) {
		t.Fatalf("cleared tmux pane still emitted explicit #000000 bg: %q", afterBytes)
	}
	if !bytes.Contains(afterBytes, []byte("\x1b[38;2;255;255;255m")) {
		t.Fatalf("cleared tmux pane lost white foreground text: %q", afterBytes)
	}
}

func TestShippedThemeKeepsTransparentDefaultAndOpaqueSelection(t *testing.T) {
	alacritty, err := os.ReadFile(filepath.Join("..", "..", "theme", "alacritty.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"transparent_background_colors = false",
		"size = 7",
		"opacity = 0.0",
		"[colors.selection]\ntext = \"#000000\"\nbackground = \"#ffffff\"",
	} {
		if !strings.Contains(string(alacritty), want) {
			t.Fatalf("theme/alacritty.toml missing %q", want)
		}
	}
	tmuxConf, err := os.ReadFile(filepath.Join("..", "..", "theme", "tmux.conf"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`set -g window-style "fg=#ffffff,bg=default"`,
		`set -g window-active-style "fg=#ffffff,bg=default"`,
		`set -g mode-style "bg=#ffffff,fg=#000000"`,
	} {
		if !strings.Contains(string(tmuxConf), want) {
			t.Fatalf("theme/tmux.conf missing %q", want)
		}
	}
}

func tmuxTestEnv(home, tmuxTmp string) []string {
	var env []string
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "HOME=") || strings.HasPrefix(entry, "TMUX=") || strings.HasPrefix(entry, "TMUX_TMPDIR=") || strings.HasPrefix(entry, "TESSERACT_SKIP_LOGIN_THEME=") {
			continue
		}
		env = append(env, entry)
	}
	return append(env,
		"HOME="+home,
		"TMUX_TMPDIR="+tmuxTmp,
		"TESSERACT_SKIP_LOGIN_THEME=1",
		"TERM=xterm-256color",
	)
}

func execTmux(env []string, args ...string) *exec.Cmd {
	cmd := exec.Command("tmux", args...)
	cmd.Env = env
	return cmd
}

func runTmux(t *testing.T, env []string, args ...string) string {
	t.Helper()
	out, err := execTmux(env, args...).CombinedOutput()
	if err != nil {
		t.Fatalf("tmux %v: %v\n%s", args, err, out)
	}
	return string(out)
}

func runHook(t *testing.T, env []string, hook, theme string) {
	t.Helper()
	cmd := exec.Command("bash", hook, theme)
	cmd.Env = env
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hook %s: %v\n%s", theme, err, out)
	}
}

func waitForPaneBg(t *testing.T, env []string, want string) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		bgs := strings.Fields(runTmux(t, env, "list-panes", "-a", "-F", "#{pane_bg}"))
		allMatch := len(bgs) > 0
		for _, bg := range bgs {
			if bg != want {
				allMatch = false
				break
			}
		}
		if allMatch {
			return
		}
		time.Sleep(15 * time.Millisecond)
	}
	assertPaneBgs(t, env, want)
}

func assertPaneBgs(t *testing.T, env []string, want string) {
	t.Helper()
	bgs := strings.Fields(runTmux(t, env, "list-panes", "-a", "-F", "#{pane_bg}"))
	if len(bgs) == 0 {
		t.Fatal("no tmux panes found")
	}
	for i, bg := range bgs {
		if bg != want {
			t.Fatalf("pane %d pane_bg = %q, want %q (all: %v)", i, bg, want, bgs)
		}
	}
}

func openPTY(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatalf("open /dev/ptmx: %v", err)
	}
	var unlock int32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(syscall.TIOCSPTLCK), uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		master.Close()
		t.Fatalf("TIOCSPTLCK: %v", errno)
	}
	var ptyNum uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), uintptr(syscall.TIOCGPTN), uintptr(unsafe.Pointer(&ptyNum))); errno != 0 {
		master.Close()
		t.Fatalf("TIOCGPTN: %v", errno)
	}
	slave, err := os.OpenFile(fmt.Sprintf("/dev/pts/%d", ptyNum), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		master.Close()
		t.Fatalf("open /dev/pts/%d: %v", ptyNum, err)
	}
	return master, slave
}

func captureTmuxAttach(t *testing.T, env []string, session string) []byte {
	t.Helper()
	master, slave := openPTY(t)
	defer master.Close()

	cmd := execTmux(env, "attach-session", "-t", session)
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	if err := cmd.Start(); err != nil {
		slave.Close()
		t.Fatalf("start tmux attach: %v", err)
	}
	slave.Close()

	var buf bytes.Buffer
	done := make(chan struct{})
	go func() {
		defer close(done)
		tmp := make([]byte, 4096)
		for {
			n, err := master.Read(tmp)
			if n > 0 {
				buf.Write(tmp[:n])
			}
			if err != nil {
				return
			}
		}
	}()

	time.Sleep(200 * time.Millisecond)
	_ = execTmux(env, "detach-client", "-s", session).Run()
	_ = cmd.Wait()
	_ = master.Close()
	<-done
	return buf.Bytes()
}
