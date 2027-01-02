package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ryangerardwilson/millennium-falcon/internal/assets"
	"github.com/ryangerardwilson/millennium-falcon/internal/batterywatch"
	musicacli "github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/cli"
	"github.com/ryangerardwilson/millennium-falcon/internal/browser"
	"github.com/ryangerardwilson/millennium-falcon/internal/clean"
	"github.com/ryangerardwilson/millennium-falcon/internal/desktop"
	"github.com/ryangerardwilson/millennium-falcon/internal/keyd"
	"github.com/ryangerardwilson/millennium-falcon/internal/peer"
	"github.com/ryangerardwilson/millennium-falcon/internal/powersaver"
	"github.com/ryangerardwilson/millennium-falcon/internal/quickshell"
	"github.com/ryangerardwilson/millennium-falcon/internal/reboot"
	"github.com/ryangerardwilson/millennium-falcon/internal/slack"
	"github.com/ryangerardwilson/millennium-falcon/internal/sleepwatch"
	"github.com/ryangerardwilson/millennium-falcon/internal/snapshot"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
	"github.com/ryangerardwilson/millennium-falcon/internal/tool"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

const usage = "valid shape: mf open picker | mf open browser | mf open space | mf reload bindings | mf restore sessions | mf snapshot sessions | mf watch sleep | mf watch battery | mf reboot | mf shutdown | mf attach session <name> | mf quickshell list | mf quickshell select <name> | mf space list | mf space new | mf space focus <workspace-id> <address> | mf space move <workspace-id> <address> | mf space close <workspace-id> | mf display watch | mf display status | mf display pin <workspace-id> | mf km config [<checkout>] | mf km apply [<checkout>] | mf km status | mf musica | mf slack | " + desktop.Usage + " | " + clean.Usage + " | " + powersaver.Usage + " | " + tool.Usage + " | " + peer.Usage

type command struct {
	name  string
	value string
}

func Run(argv []string, api *tmux.API, out io.Writer, errOut io.Writer) int {
	if api == nil {
		api = tmux.NewAPI(nil)
	}
	if out == nil {
		out = os.Stdout
	}
	if errOut == nil {
		errOut = os.Stderr
	}
	if len(argv) == 0 {
		return runHelp(nil, out, errOut)
	}
	if argv[0] == "help" || argv[0] == "-h" || argv[0] == "--help" {
		return runHelp(argv[1:], out, errOut)
	}
	if len(argv) == 1 && (argv[0] == "version" || argv[0] == "-v" || argv[0] == "--version") {
		fmt.Fprintln(out, version.Version)
		return 0
	}
	if len(argv) == 1 && argv[0] == "upgrade" {
		return upgradeApp(api, errOut)
	}
	if argv[0] == "version" || argv[0] == "upgrade" {
		fmt.Fprintln(errOut, "global actions must be used alone")
		return 1
	}
	if code, ok := runFeature(argv, api, out, errOut); ok {
		return code
	}

	if shouldPrepareTmux(argv) {
		parsed, err := parseArgs(argv)
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		if parsed.name == "session" {
			if _, err := snapshot.RestoreSavedSessionsIfNeeded(api); err != nil {
				fmt.Fprintln(errOut, err)
				return 1
			}
			// A managed session that cannot be put back does not stop the attach.
			if err := peer.Reapply(api); err != nil {
				fmt.Fprintln(errOut, "mf: managed sessions:", err)
			}
		}
		if _, err := tmux.EnsureIndexSession(api); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
	}

	if err := dispatch(argv, api, out); err != nil {
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

// runFeature handles commands that do not prepare tmux. ok is false when
// argv belongs to the session commands.
func runFeature(argv []string, api *tmux.API, out io.Writer, errOut io.Writer) (int, bool) {
	switch {
	case argv[0] == "r3x" || argv[0] == "musica":
		return musicacli.Command(argv[1:], os.Stdin, out, errOut), true
	case argv[0] == "km":
		return runKM(argv[1:], api, out, errOut), true
	case isSpaceCommand(argv):
		return runSpace(argv, api, out, errOut), true
	case isDisplayCommand(argv):
		return runDisplay(argv, out, errOut), true
	case len(argv) == 2 && argv[0] == "restore" && argv[1] == "desktop":
		return restoreDesktop(out, errOut), true
	case len(argv) == 2 && argv[0] == "watch" && argv[1] == "sleep":
		if err := sleepwatch.Run(func() error { return reboot.Checkpoint(api, errOut) }); err != nil {
			fmt.Fprintln(errOut, err)
			return 1, true
		}
		return 0, true
	case len(argv) == 2 && argv[0] == "watch" && argv[1] == "battery":
		err := batterywatch.Run(context.Background(), batterywatch.Options{
			ErrOut: errOut,
			Shutdown: func(capacity int, stillCritical func() bool) (bool, error) {
				return reboot.EmergencyShutdown(reboot.LocalEmergency(api, stillCritical), capacity, out, errOut)
			},
		})
		if err != nil {
			fmt.Fprintln(errOut, err)
			return 1, true
		}
		return 0, true
	case len(argv) == 1 && argv[0] == "reboot":
		return reboot.Run(reboot.Local(api), out, errOut), true
	case len(argv) == 1 && argv[0] == "shutdown":
		return reboot.Shutdown(reboot.Local(api), out, errOut), true
	case argv[0] == "tool":
		return tool.Run(argv[1:], out, errOut), true
	case argv[0] == "slack":
		return slack.Command(argv[1:]), true
	case argv[0] == "fork":
		return peer.ForkCommand(argv[1:], api, out, errOut), true
	case peer.IsCommand(argv):
		return peer.Run(argv, api, out, errOut), true
	case desktop.IsCommand(argv):
		return desktop.Run(argv, out, errOut), true
	case argv[0] == "clean":
		return clean.Run(argv[1:], out, errOut), true
	case argv[0] == "powersaver":
		return powersaver.Run(argv[1:], out, errOut), true
	default:
		return 0, false
	}
}

func RunInvoked(argv0 string, argv []string, api *tmux.API, out io.Writer, errOut io.Writer) int {
	switch filepath.Base(argv0) {
	case "musica":
		return musicacli.Command(argv, os.Stdin, out, errOut)
	case "km":
		argv = append([]string{"km"}, argv...)
	}
	return Run(argv, api, out, errOut)
}

func runKM(argv []string, api *tmux.API, out io.Writer, errOut io.Writer) int {
	if len(argv) == 0 || (len(argv) == 1 && argv[0] == "help") {
		keyd.WriteHelp(out)
		return 0
	}
	if len(argv) == 1 && argv[0] == "version" {
		fmt.Fprintln(out, version.Version)
		return 0
	}
	if len(argv) == 1 && argv[0] == "upgrade" {
		return upgradeApp(api, errOut)
	}
	if (len(argv) == 1 || len(argv) == 2) && (argv[0] == "apply" || argv[0] == "config") {
		dir := "."
		if len(argv) == 2 {
			dir = argv[1]
		}
		if argv[0] == "apply" {
			return applyKM(keyd.NewRunner(out, errOut, os.Stdin), dir, errOut)
		}
		return configKM(keyd.NewRunner(out, errOut, os.Stdin), dir, errOut)
	}
	if len(argv) == 1 && argv[0] == "status" {
		return keyd.NewRunner(out, errOut, os.Stdin).Run(argv)
	}
	keyd.WriteHelp(out)
	return 1
}

func dispatchInternal(argv []string, api *tmux.API, out io.Writer) (bool, error) {
	if len(argv) == 0 {
		return false, nil
	}
	switch argv[0] {
	case "quickshell":
		payload, err := quickshell.APIPayload(api, argv[1:])
		if err != nil {
			return true, err
		}
		return true, json.NewEncoder(out).Encode(payload)
	case "__picker-payload":
		if len(argv) != 1 {
			return false, nil
		}
		payload, err := quickshell.Payload(api, "")
		if err != nil {
			return true, err
		}
		return true, json.NewEncoder(out).Encode(payload)
	case "__picker-create":
		if len(argv) != 3 {
			return false, nil
		}
		_, err := quickshell.CreateSessionForPicker(api, argv[1], argv[2])
		return true, err
	case "__picker-delete":
		if len(argv) != 3 {
			return false, nil
		}
		_, err := quickshell.DeleteSessionForPicker(api, argv[1], argv[2])
		return true, err
	case "__picker-rename":
		if len(argv) != 4 {
			return false, nil
		}
		_, err := quickshell.RenameSessionForPicker(api, argv[1], argv[2], argv[3])
		return true, err
	case "__desktop-select":
		if len(argv) != 2 {
			return false, nil
		}
		_, err := quickshell.DesktopSelectSession(api, argv[1])
		return true, err
	case "__commit":
		if len(argv) != 1 {
			return false, nil
		}
		return true, writeCommit(out)
	case "__install-assets":
		if len(argv) != 2 {
			return false, nil
		}
		return true, assets.Write(argv[1])
	case "__render-tmux-config":
		if len(argv) != 4 {
			return false, nil
		}
		return true, assets.RenderTmuxConfig(argv[1], argv[2], argv[3])
	case "__ensure-grok-sidebar":
		if len(argv) != 1 {
			return false, nil
		}
		home, err := os.UserHomeDir()
		if err != nil {
			return true, err
		}
		return true, tool.EnsureGrokSidebarOff(home)
	default:
		return false, nil
	}
}

func dispatch(argv []string, api *tmux.API, out io.Writer) error {
	if handled, err := dispatchInternal(argv, api, out); handled {
		return err
	}

	parsed, err := parseArgs(argv)
	if err != nil {
		return err
	}
	switch parsed.name {
	case "picker":
		return openPicker(api)
	case "reload":
		return tmux.ReloadManagedConfig(api)
	case "restore":
		if _, err := snapshot.RestoreSavedSessions(api); err != nil {
			return err
		}
		return peer.Reapply(api)
	case "snapshot":
		_, err := snapshot.WriteRuntimeSnapshotIfNonempty(api, nil)
		if err != nil {
			return err
		}
		reboot.MirrorOwn()
		return nil
	case "browser":
		rc := browser.Run(api, true)
		if rc != 0 {
			return fmt.Errorf("browser exited with status %d", rc)
		}
		return nil
	case "session":
		tmux.EnsureIndexSession(api)
		rc := tmux.AttachOrCreateSession(api, parsed.value)
		if rc != 0 {
			return fmt.Errorf("tmux exited with status %d", rc)
		}
		return nil
	default:
		return fmt.Errorf(usage)
	}
}

func parseArgs(argv []string) (command, error) {
	if len(argv) == 2 && argv[0] == "open" && argv[1] == "picker" {
		return command{name: "picker"}, nil
	}
	if len(argv) == 2 && argv[0] == "open" && argv[1] == "browser" {
		return command{name: "browser"}, nil
	}
	if len(argv) == 2 && argv[0] == "reload" && argv[1] == "bindings" {
		return command{name: "reload"}, nil
	}
	if len(argv) == 2 && argv[0] == "restore" && argv[1] == "sessions" {
		return command{name: "restore"}, nil
	}
	if len(argv) == 2 && argv[0] == "snapshot" && argv[1] == "sessions" {
		return command{name: "snapshot"}, nil
	}
	if len(argv) == 3 && argv[0] == "attach" && argv[1] == "session" && argv[2] != "" && argv[2][0] != '-' {
		return command{name: "session", value: argv[2]}, nil
	}
	return command{}, fmt.Errorf(usage)
}

func shouldPrepareTmux(argv []string) bool {
	parsed, err := parseArgs(argv)
	if err != nil {
		return false
	}
	return parsed.name == "browser" || parsed.name == "session"
}

func openPicker(api *tmux.API) error {
	selection, err := quickshell.PickSession(api, appDir(api))
	if err != nil {
		if _, restoreErr := snapshot.RestoreSavedSessionsIfNeeded(api); restoreErr != nil {
			return restoreErr
		}
		if stdinIsTerminal() && stdoutIsTerminal() {
			rc := browser.Run(api, false)
			if rc != 0 {
				return fmt.Errorf("browser exited with status %d", rc)
			}
			return nil
		}
		rc := tmux.AttachOrCreateSession(api, tmux.IndexSessionName)
		if rc != 0 {
			return fmt.Errorf("tmux exited with status %d", rc)
		}
		return nil
	}
	if selection == nil {
		return nil
	}
	sessionName, err := quickshell.ValidateSessionName(selection.Name)
	if err != nil {
		return err
	}
	if selection.Action == "select" && !api.HasSession(sessionName) {
		return fmt.Errorf("No such session: %s", sessionName)
	}
	rc := tmux.AttachOrCreateSession(api, sessionName)
	if rc != 0 {
		return fmt.Errorf("tmux exited with status %d", rc)
	}
	return nil
}

func upgradeApp(api *tmux.API, errOut io.Writer) int {
	script := filepath.Join(appDir(api), "install.sh")
	if _, err := os.Stat(script); err != nil {
		if local, localErr := filepath.Abs("install.sh"); localErr == nil {
			if _, statErr := os.Stat(local); statErr == nil {
				script = local
			}
		}
	}
	if _, err := os.Stat(script); err != nil {
		fmt.Fprintf(errOut, "install.sh is missing: %s\n", script)
		return 1
	}
	cmd := exec.Command("bash", script, "upgrade")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return exitErr.ExitCode()
		}
		fmt.Fprintln(errOut, err)
		return 1
	}
	return 0
}

func appDir(api *tmux.API) string {
	if value := api.Env["TM_APP_DIR"]; value != "" {
		return value
	}
	return assets.DefaultAppDir(api.Env["HOME"])
}

func stdinIsTerminal() bool {
	info, err := os.Stdin.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}

func stdoutIsTerminal() bool {
	info, err := os.Stdout.Stat()
	return err == nil && (info.Mode()&os.ModeCharDevice) != 0
}
