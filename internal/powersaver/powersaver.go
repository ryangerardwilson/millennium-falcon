// Package powersaver manages Millennium Falcon's power-saver toggle,
// turning continuous desktop, screensaver, and overlay animations off on demand.
package powersaver

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

// Usage is the CLI shape for mf powersaver.
const Usage = "mf powersaver on | mf powersaver off | mf powersaver toggle | mf powersaver status"

// Controller manages powersaver state with explicit dependencies (SO-10).
type Controller struct {
	Refresh func(home string)
}

// DefaultController returns a Controller wired to the live Quickshell notifier.
func DefaultController() Controller {
	return Controller{Refresh: notifyQuickshell}
}

// StatePath returns the persistent state file path for powersaver.
func StatePath(home string) string {
	if override := strings.TrimSpace(os.Getenv("POWERSAVER_STATE_FILE")); override != "" {
		return override
	}
	return filepath.Join(paths.Resolve(home).Root, "state", "powersaver")
}

// Enabled reports whether powersaver mode is currently enabled.
func Enabled(home string) bool {
	data, err := os.ReadFile(StatePath(home))
	if err != nil {
		return false
	}
	return strings.EqualFold(strings.TrimSpace(string(data)), "on")
}

// Set persists powersaver mode and triggers an immediate live refresh.
func Set(home string, on bool) error {
	return DefaultController().Set(home, on)
}

// Set persists powersaver mode and invokes c.Refresh.
func (c Controller) Set(home string, on bool) error {
	path := StatePath(home)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create powersaver state directory: %w", err)
	}
	val := "off\n"
	if on {
		val = "on\n"
	}
	if err := os.WriteFile(path, []byte(val), 0o600); err != nil {
		return fmt.Errorf("write powersaver state: %w", err)
	}
	if c.Refresh != nil {
		c.Refresh(home)
	}
	return nil
}

// HelpDoc returns the structured CLI help document for mf powersaver.
func HelpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf powersaver",
		Version: version.Version,
		Summary: "Turn continuous background, screensaver, and overlay animations off or back on.",
		Usage:   []string{"mf powersaver <on|off|toggle|status>"},
		Sections: []clihelp.Section{
			{
				Title: "Commands",
				Rows: []clihelp.Row{
					{Command: "on", Summary: "Enable power saver and turn animations off immediately"},
					{Command: "off", Summary: "Disable power saver and restore animations (when on AC power)"},
					{Command: "toggle", Summary: "Toggle power saver between on and off"},
					{Command: "status", Summary: "Print the current power saver state (default with no args)"},
					{Command: "help", Summary: "Show this help"},
				},
			},
		},
		Hints: []string{
			"State persists at `~/.mf/state/powersaver`.",
		},
	}
}

// Run executes `mf powersaver [args...]`.
func Run(argv []string, out, errOut io.Writer) int {
	return DefaultController().Run(argv, out, errOut)
}

// Run executes `mf powersaver [args...]` with c's notifier.
func (c Controller) Run(argv []string, out, errOut io.Writer) int {
	if len(argv) == 0 || (len(argv) == 1 && argv[0] == "status") {
		printState(out, Enabled(""))
		return 0
	}
	if len(argv) == 1 && (argv[0] == "help" || argv[0] == "-h" || argv[0] == "--help") {
		HelpDoc().Render(out)
		return 0
	}
	if len(argv) == 1 {
		switch argv[0] {
		case "on":
			return c.applyAndPrint(true, out, errOut)
		case "off":
			return c.applyAndPrint(false, out, errOut)
		case "toggle":
			return c.applyAndPrint(!Enabled(""), out, errOut)
		}
	}
	fmt.Fprintf(errOut, "valid shape: %s\n", Usage)
	return 2
}

func (c Controller) applyAndPrint(on bool, out, errOut io.Writer) int {
	if err := c.Set("", on); err != nil {
		fmt.Fprintf(errOut, "mf powersaver: %v\n", err)
		return 1
	}
	printState(out, on)
	return 0
}

func printState(out io.Writer, on bool) {
	if on {
		fmt.Fprintln(out, "powersaver on")
		return
	}
	fmt.Fprintln(out, "powersaver off")
}

func notifyQuickshell(home string) {
	qs, err := exec.LookPath("quickshell")
	if err != nil {
		return
	}
	resolved := paths.Resolve(home).Home
	for _, target := range [][2]string{
		{"musica-underlay", "underlay"},
		{"widget-chrome", "chrome"},
	} {
		dir := filepath.Join(resolved, ".config", "quickshell", target[0])
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		_ = exec.CommandContext(ctx, qs, "ipc", "--path", dir, "call", target[1], "refresh").Run()
		cancel()
	}
}
