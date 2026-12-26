package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

func TestRunHelpDoesNotNeedTmux(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"help"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "cockpit|cp [screen]") || !strings.Contains(out.String(), "open <picker|browser|space>") {
		t.Fatalf("help missing command list:\n%s", out.String())
	}
}

func TestRunVersionDoesNotNeedTmux(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"version"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != version.Version {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestRunRejectsRemovedBareCommands(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"restore"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code == 0 {
		t.Fatal("expected invalid command to fail")
	}
	if !strings.Contains(errOut.String(), "valid shape") {
		t.Fatalf("unexpected stderr: %s", errOut.String())
	}
}

func TestRunInvokedAsKMPrintsTesseractVersion(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := RunInvoked("/usr/local/bin/km", []string{"version"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != version.Version {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestRunInvokedAsMusicaPrintsTesseractVersion(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := RunInvoked("/usr/local/bin/musica", []string{"version"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != version.Version {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestRunMusicaVersionDoesNotPrepareTmux(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"musica", "version"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if strings.TrimSpace(out.String()) != version.Version {
		t.Fatalf("unexpected version output: %q", out.String())
	}
}

func TestRunKMHelpDoesNotPrepareTmux(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"km"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if !strings.Contains(out.String(), "mf km") || !strings.Contains(out.String(), "config [<checkout>]") {
		t.Fatalf("help missing keyd command:\n%s", out.String())
	}
}

// desktopEnv points every path a desktop command reads into a temporary
// directory, with stub omarchy, hyprctl, s3, and tmux first on PATH. It
// returns the stub directory, where each stub logs its calls.
func desktopEnv(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"omarchy", "hyprctl", "s3", "tmux"} {
		script := "#!/bin/bash\necho \"$*\" >>\"" + filepath.Join(root, name+".log") + "\"\nexit 0\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("HOME", filepath.Join(root, "home"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "home", ".config"))
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(root, "run"))
	t.Setenv("PATH", bin+":/usr/bin:/bin")
	t.Setenv("SQLX_ROOT", "")
	t.Setenv("SQLX_RUNTIME", "")
	return root
}

func TestRunListDesktopDoesNotTouchTmux(t *testing.T) {
	root := desktopEnv(t)
	var out bytes.Buffer
	var errOut bytes.Buffer

	code := Run([]string{"list", "desktop"}, tmux.NewAPI(map[string]string{"HOME": os.Getenv("HOME"), "PATH": os.Getenv("PATH")}), &out, &errOut)

	if code != 0 {
		t.Fatalf("unexpected code: %d stderr=%s", code, errOut.String())
	}
	if _, err := os.Stat(filepath.Join(root, "tmux.log")); !os.IsNotExist(err) {
		t.Fatalf("list desktop ran tmux: %v", err)
	}
}

func TestHelpListsDesktopCommands(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	Run([]string{"help", "desktop"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	for _, command := range []string{"mf set theme", "mf set font", "mf set background", "mf register plugin", "mf unregister plugin", "mf list desktop", "mf apply desktop", "mf apply rig", "mf apply theme", "mf snapshot desktop", "mf snapshot rig", "mf restore desktop", "mf clean plan", "mf clean disk"} {
		if !strings.Contains(out.String(), command) {
			t.Errorf("help is missing %q", command)
		}
		if !strings.Contains(usage, command) {
			t.Errorf("usage is missing %q", command)
		}
	}
}

func TestHelpListsToolCommands(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	Run([]string{"help", "tool"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	for _, command := range []string{"mf tool list", "mf tool snapshot", "mf tool apply", "mf tool set grok vim", "mf tool set grok memory", "mf tool set grok sidebar", "mf tool set codex theme", "mf tool bind codex", "mf tool unbind codex"} {
		if !strings.Contains(out.String(), command) {
			t.Errorf("help is missing %q", command)
		}
		if !strings.Contains(usage, command) {
			t.Errorf("usage is missing %q", command)
		}
	}
}

func TestHelpListsReboot(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	Run([]string{"help"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if !strings.Contains(out.String(), "reboot") || !strings.Contains(usage, "mf reboot") {
		t.Fatal("help or usage is missing mf reboot")
	}
}

func TestHelpListsForkAndNotContinue(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	Run([]string{"help", "peer"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if !strings.Contains(out.String(), "mf fork <session> <position> [<agent>]") || !strings.Contains(usage, "mf fork <session> <position> [<agent>]") {
		t.Fatalf("help or usage is missing mf fork [<agent>]:\n%s\n%s", out.String(), usage)
	}
	if strings.Contains(out.String(), "mf continue") || strings.Contains(usage, "mf continue") {
		t.Fatalf("help or usage still mentions tesseract continue")
	}
	out.Reset()
	errOut.Reset()
	if code := Run([]string{"continue", "abc", "1", "claude"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut); code == 0 {
		t.Fatal("expected tesseract continue to be refused")
	}
}

func TestHelpListsShutdown(t *testing.T) {
	var out bytes.Buffer
	var errOut bytes.Buffer

	Run([]string{"help"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut)

	if !strings.Contains(out.String(), "shutdown") || !strings.Contains(usage, "mf shutdown") {
		t.Fatal("help or usage is missing mf shutdown")
	}
}

func TestRunPowersaverDoesNotNeedTmux(t *testing.T) {
	t.Setenv("MF_ROOT", t.TempDir())
	t.Setenv("POWERSAVER_STATE_FILE", "")
	var out, errOut bytes.Buffer

	if code := Run([]string{"powersaver", "on"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver on" {
		t.Fatalf("powersaver on: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	out.Reset()
	if code := Run([]string{"powersaver", "off"}, tmux.NewAPI(map[string]string{"HOME": t.TempDir()}), &out, &errOut); code != 0 || strings.TrimSpace(out.String()) != "powersaver off" {
		t.Fatalf("powersaver off: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
