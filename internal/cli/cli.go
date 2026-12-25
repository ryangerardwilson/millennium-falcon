package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/ryangerardwilson/millennium-falcon/internal/assets"
	musicacli "github.com/ryangerardwilson/millennium-falcon/internal/bots/r3x/cli"
	"github.com/ryangerardwilson/millennium-falcon/internal/browser"
	"github.com/ryangerardwilson/millennium-falcon/internal/clean"
	"github.com/ryangerardwilson/millennium-falcon/internal/desktop"
	"github.com/ryangerardwilson/millennium-falcon/internal/keyd"
	"github.com/ryangerardwilson/millennium-falcon/internal/peer"
	"github.com/ryangerardwilson/millennium-falcon/internal/quickshell"
	"github.com/ryangerardwilson/millennium-falcon/internal/reboot"
	"github.com/ryangerardwilson/millennium-falcon/internal/slack"
	"github.com/ryangerardwilson/millennium-falcon/internal/sleepwatch"
	"github.com/ryangerardwilson/millennium-falcon/internal/snapshot"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
	"github.com/ryangerardwilson/millennium-falcon/internal/tool"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

const usage = "valid shape: mf open picker | mf open browser | mf open space | mf reload bindings | mf restore sessions | mf snapshot sessions | mf watch sleep | mf reboot | mf shutdown | mf attach session <name> | mf quickshell list | mf quickshell select <name> | mf space list | mf space new | mf space focus <workspace-id> <address> | mf space move <workspace-id> <address> | mf space close <workspace-id> | mf display watch | mf display status | mf display pin <workspace-id> | mf km config [<checkout>] | mf km apply [<checkout>] | mf km status | mf musica | mf slack | " + desktop.Usage + " | " + clean.Usage + " | " + tool.Usage + " | " + peer.Usage

const helpText = `mf (millennium-falcon)
personal OS overlay above vanilla Omarchy: ship core, Cockpit, and five bots

ship & setup:
  mf help
    show this help
  mf version
    print the installed version
  mf bootstrap [--quiet|--push-secrets]
    load credentials from nebula crypt, restore ~/.mf/config/, sync skills, wire harnesses
  mf config [status|path|validate|migrate|backup|restore]
    manage secret-free YAML configs under ~/.mf/config/ and Nebula S3 backup

cockpit & bots:
  mf cockpit [screen]
    operator terminal (crusade, km, looptab, skills, health, docs, books, rec, l337, slack, o, l, cyclotree, tunnel, pass, deport, xl)
  mf r2d2 <tool>
    tooling bot (ast, clippy, deport, dirt, gcal, gmail, idealake, mess, notify, pass, slack, tunnel, version)
  mf k2so <cmd>
    security harness (claude, codex, grok, agy, fork, harness)
  mf c3po
    ryangerardwilson.com website droid (copy management TUI)
  mf r3x [serve|reload|end|config|play|open]
    DJ music player and Nebula S3 music sync
  mf l337 [mcp|index|search|get|list|remember|forget|harvest|dream|sync|status]
    shared cross-agent memory and stdio MCP server

ship features:
  open the graphical radial session picker
  # open picker
  mf open picker

  open the terminal session browser
  # open browser
  mf open browser

  open the hyprland navigator: workspaces left to right, each one's windows stacked front to back
  # open space
  mf open space

  clean tesseract-managed bindings from the live tmux server and reapply them
  # reload bindings
  mf reload bindings

  restore saved tmux sessions now
  # restore sessions
  mf restore sessions

  restart every live claude, codex, and grok pane and resume its conversation
  # restart sessions
  mf restart sessions

  save the current tmux sessions now
  # snapshot sessions
  mf snapshot sessions

  watch logind PrepareForSleep signals and checkpoint sessions + local durable mirrors before sleep
  # watch sleep
  mf watch sleep

  save the sessions, wait until nebula keep has copied every database it tracks, then reboot;
  a failed save or a database still unkept stops it before the reboot
  # reboot
  mf reboot

  save the sessions, wait until nebula keep has copied every database it tracks, then shut down;
  a failed save or a database still unkept stops it before the shutdown
  # shutdown
  mf shutdown

  attach to a named session, or create it first if needed
  # attach session <session_name>
  mf attach session super

  expose tmux session data and actions for user-owned Quickshell config
  # quickshell list | quickshell select <session_name>
  mf quickshell list
  mf quickshell select super

  print the hyprland workspaces and their apps as JSON, focus one app, or move one window to a workspace
  # space list | space focus <workspace_id> <address> | space move <workspace_id> <address>
  mf space list
  mf space focus 3 0x55d0000000d4
  mf space move 2 0x55d0000000d4

  add the workspace past the highest id and land on it, or close every app on one workspace gracefully
  # space new | space close <workspace_id>
  mf space new
  mf space close 4

  mirror the laptop on the external screen and keep it mirrored, print the pin or mirror, or pin a workspace to the external screen and pin it again to return to mirror
  # display watch | display status | display pin <workspace_id>
  mf display watch
  mf display status
  mf display pin 3

  edit, install, or inspect the keyd sticky-keys config, keyd/keyd.config in a tesseract
  checkout; km apply installs it only from a clean commit on origin/main
  # km config [<checkout>] | km apply [<checkout>] | km status
  mf km config
  mf km apply
  mf km status

  play in the Musica center
  # musica
  mf musica
  mf r3x

  change the look through Omarchy, then record it; --from records where the theme installs from
  # set theme <id> [--from <git-url>] | set font <name> | set background <path>
  mf set theme tokyo-night
  mf set theme ember --from https://github.com/example/omarchy-ember-theme.git
  mf set font "JetBrainsMono Nerd Font"
  mf set background ~/Pictures/sky.png

  record an Omarchy shell plugin and its git URL or local path; apply desktop enables it
  # register plugin <id> <source>
  mf register plugin acme.weather https://github.com/acme/omarchy-weather.git

  remove a plugin from the record
  # unregister plugin <id>
  mf unregister plugin acme.weather

  make the machine match the desktop record, and install the Omarchy post-update,
  theme-set, and font-set hooks that run apply rig after an update or a menu change
  # apply desktop
  mf apply desktop

  save the live Hyprland config, shell layout, and personal plugins under ~/.mf
  # snapshot rig
  mf snapshot rig

  write the rig back to ~/.config, install the tesseract widgets and plugins, then match the desktop record
  # apply rig
  mf apply rig

  write a theme directory onto ~/.config/omarchy/themes/tesseract and, while
  mf is the live theme, ~/.local/state/omarchy/current/theme, then reload
  the background on screen when it is one of the theme's files; refused unless <dir>
  is committed in a git worktree whose HEAD is an ancestor of origin/main
  # apply theme [<dir>]   (default ./theme)
  mf apply theme

  print the desktop record, one tab-separated row per line
  # list desktop
  mf list desktop

  record the live Omarchy theme, font, and background; run once to start a record
  # snapshot desktop
  mf snapshot desktop

  rebuild a new machine from the desktop record: theme, font, background, plugins,
  the Hyprland guard line, then km apply from the working directory's checkout;
  stops when the recorded font is not installed
  # restore desktop
  mf restore desktop

  plan or run the disk cleaner; plan_only in the config leaves the plan unexecuted
  # clean plan | clean run | clean disk | clean status
  mf clean plan
  mf clean disk

  keep the Grok, Claude, Codex, and Antigravity themes, Grok memory, Grok sidebar, Claude and Antigravity permission mode,
  and the Codex key bindings in the tool record; apply writes only the keys tesseract owns in
  each tool's files and never runs Omarchy; Claude's and Antigravity's keybindings.json are
  claude/keybindings.json and agy/keybindings.json in git, and install.sh installs them
  # tool list | tool snapshot [grok|claude|codex|agy] | tool apply [grok|claude|codex|agy]
  mf tool list
  mf tool snapshot
  mf tool apply codex
  # tool set grok theme <name> | tool set grok vim on|off | tool set grok memory on|off | tool set grok sidebar on|off | tool set grok prompt-bg <value>
  # tool set claude theme <name> | tool set claude tui <name> | tool set claude permission-mode <name>
  # tool set claude skip-permission-prompt on|off | tool set codex theme <name>
  # tool set agy color-scheme <name> | tool set agy alt-screen <name>
  # tool set agy tool-permission <name> | tool set agy artifact-review <name>
  mf tool set grok vim on
  mf tool set grok memory on
  mf tool set grok sidebar off
  mf tool set codex theme mono-dark
  # tool bind codex <scope> <action> <chord>[,<chord>...] | tool unbind codex <scope> <action>
  mf tool bind codex pager scroll_up up,k,ctrl-k
  mf tool unbind codex composer queue

  mark a session managed: one window, panes side by side, a name of letters, digits,
  '-' and '_' (r2d2 is fine; super is reserved); add a pane at the right; put the row back
  after a split, new window, break-pane, or join-pane; print the managed record
  # manage session <name> | add pane <session> [<dir>] | enforce row <session> | list managed
  mf manage session abc
  mf add pane abc
  mf enforce row abc
  mf list managed

  where an agent start lands: the pane's session, its managed kind (work, super, or -), and
  the pane's pid; stamp a pane of a managed session that has no peer; make a detached
  managed work session named from a directory (next free name, never super; a recorded
  name whose session is gone and will not be restored is taken again) and run the
  command in its pane, or become its tmux client with --attach. mf k2so claude, codex, and
  grok resolve and stamp, so a bare agent name in tmux runs in a managed session
  # resolve session <pane-id> | stamp pane <pane-id> | start session <dir> [--attach] [--env NAME=VALUE]... -- <command...>
  mf resolve session %5
  mf stamp pane %5
  mf start session ~/OpenSource/millennium-falcon --attach -- mf k2so claude

  print the peer id at a managed session's position from the left, or stamped on a pane;
  each pane of a managed session is stamped with a k2so peer id when it is made
  # resolve peer <session> <position> | resolve pane <pane-id>
  mf resolve peer abc 3
  mf resolve pane %5

  fork that peer's agent into this pane, as the same agent or as claude, grok,
  agy, or codex
  # fork <session> <position> [<agent>]
  mf fork genie 1
  mf fork genie 1 claude

  print where a peer sits now
  # locate peer <peer-id>
  mf locate peer 3f2a9c0d1e4b5a6c

  print every peer of the managed sessions left to right: its address, what runs there, its
  harness Session, and "stale: restart" when that Session started with an older harness than
  the installed k2so
  # list peers [--json]
  mf list peers

  make the permanent super session for super agents; once made it keeps its name, is not killed,
  and comes back on restore, attach, and when any session closes. Super panes keep red borders
  and the same background as work panes
  # ensure super | enforce super
  mf ensure super

  inside the browser, create or rename a named session
  # n | r
  n
`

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
	if len(argv) == 0 || (len(argv) == 1 && argv[0] == "help") {
		fmt.Fprint(out, helpText)
		return 0
	}
	if len(argv) == 1 && argv[0] == "version" {
		fmt.Fprintln(out, version.Version)
		return 0
	}
	if len(argv) == 1 && argv[0] == "upgrade" {
		return upgradeApp(api, errOut)
	}
	if argv[0] == "help" || argv[0] == "version" || argv[0] == "upgrade" {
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
				fmt.Fprintln(errOut, "tesseract: managed sessions:", err)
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

func dispatch(argv []string, api *tmux.API, out io.Writer) error {
	if len(argv) > 0 && argv[0] == "quickshell" {
		payload, err := quickshell.APIPayload(api, argv[1:])
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(payload)
	}
	if len(argv) == 1 && argv[0] == "__picker-payload" {
		payload, err := quickshell.Payload(api, "")
		if err != nil {
			return err
		}
		return json.NewEncoder(out).Encode(payload)
	}
	if len(argv) == 3 && argv[0] == "__picker-create" {
		_, err := quickshell.CreateSessionForPicker(api, argv[1], argv[2])
		return err
	}
	if len(argv) == 3 && argv[0] == "__picker-delete" {
		_, err := quickshell.DeleteSessionForPicker(api, argv[1], argv[2])
		return err
	}
	if len(argv) == 4 && argv[0] == "__picker-rename" {
		_, err := quickshell.RenameSessionForPicker(api, argv[1], argv[2], argv[3])
		return err
	}
	if len(argv) == 2 && argv[0] == "__desktop-select" {
		_, err := quickshell.DesktopSelectSession(api, argv[1])
		return err
	}
	if len(argv) == 1 && argv[0] == "__commit" {
		return writeCommit(out)
	}
	if len(argv) == 2 && argv[0] == "__install-assets" {
		return assets.Write(argv[1])
	}
	if len(argv) == 4 && argv[0] == "__render-tmux-config" {
		return assets.RenderTmuxConfig(argv[1], argv[2], argv[3])
	}
	if len(argv) == 1 && argv[0] == "__ensure-grok-sidebar" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		return tool.EnsureGrokSidebarOff(home)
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
