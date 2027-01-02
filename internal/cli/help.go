package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
	"github.com/ryangerardwilson/millennium-falcon/internal/version"
)

func mainHelpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf",
		Version: version.Version,
		Summary: "Personal OS overlay above vanilla Omarchy — ship core, Cockpit, and five bots.",
		Usage:   []string{"mf <command> [args...]"},
		Sections: []clihelp.Section{
			{
				Title: "Cockpit & Bots",
				Rows: []clihelp.Row{
					{Command: "cockpit|cp [screen]", Summary: "Operator terminal (crusade, km, looptab, skills, health, docs, books, rec, l337, ...)"},
					{Command: "r2d2 <tool>", Summary: "Tooling bot (ast, clippy, deport, dirt, gcal, gmail, idealake, mess, notify, pass, slack, tunnel)"},
					{Command: "k2so <cmd>", Summary: "Security harness (claude, codex, grok, agy, fork, harness)"},
					{Command: "c3po [cmd]", Summary: "ryangerardwilson.com website & daily release-notes droid (TUI, release, editorial)"},
					{Command: "r3x [cmd]", Summary: "DJ music player and Nebula S3 music sync"},
					{Command: "l337 <cmd>", Summary: "Shared cross-agent memory and stdio MCP server"},
				},
			},
			{
				Title: "Ship & Setup",
				Rows: []clihelp.Row{
					{Command: "bootstrap [--quiet|--push-secrets]", Summary: "Load credentials from nebula crypt, restore ~/.mf/config/, sync skills"},
					{Command: "config [status|validate|backup]", Summary: "Manage secret-free YAML configs and Nebula S3 backup"},
					{Command: "km [config|apply|status]", Summary: "Edit, apply, or inspect keyd sticky-keys config"},
					{Command: "help [topic]", Summary: "Show help (topics: sessions, space, desktop, tool, peer, all)"},
					{Command: "version", Summary: "Print the installed version"},
				},
			},
			{
				Title: "Sessions & Workspaces",
				Rows: []clihelp.Row{
					{Command: "open <picker|browser|space>", Summary: "Open the radial session picker, terminal browser, or Hyprland navigator"},
					{Command: "attach session <name>", Summary: "Attach to a tmux session, creating it if needed"},
					{Command: "snapshot|restore|restart sessions", Summary: "Checkpoint, restore, rebind, or resume tmux sessions"},
					{Command: "space <list|new|focus|move|close|snapshot|restore>", Summary: "Inspect, manage, snapshot, and restore tiled Hyprland workspaces"},
					{Command: "display <watch|status|pin>", Summary: "Mirror or pin workspaces on external displays"},
				},
			},
			{
				Title: "Peers, Desktop & Power",
				Rows: []clihelp.Row{
					{Command: "fork <session> <pos> [<agent>]", Summary: "Fork a managed peer's agent into this pane"},
					{Command: "list peers | list managed", Summary: "Inspect managed sessions and active harness peers"},
					{Command: "set <theme|font|background> ...", Summary: "Change Omarchy look and persist it to the desktop record"},
					{Command: "apply|snapshot|restore <desktop|rig>", Summary: "Snapshot, apply, or restore Hyprland rig and Omarchy desktop"},
					{Command: "tool <list|snapshot|apply|set|bind>", Summary: "Manage Claude, Codex, Grok, and Agy settings and keybindings"},
					{Command: "clean <plan|run|disk|status>", Summary: "Plan or execute disk cleanup"},
					{Command: "powersaver <on|off|toggle|status>", Summary: "Turn continuous desktop and screensaver animations off or back on"},
					{Command: "watch sleep|battery | reboot | shutdown", Summary: "Checkpoint sessions + nebula keep before sleep, critical battery, reboot, or shutdown"},
				},
			},
		},
		Hints: []string{
			"Run `mf help <topic>` for full syntax (`sessions`, `space`, `desktop`, `tool`, `peer`, `all`).",
			"Run `mf <bot> help` or `mf cockpit help` for subsystem commands.",
		},
	}
}

func topicHelpDoc(topic string) (clihelp.Doc, bool) {
	switch strings.ToLower(topic) {
	case "sessions":
		return sessionsTopicDoc(), true
	case "space", "display":
		return spaceTopicDoc(), true
	case "desktop", "clean":
		return desktopTopicDoc(), true
	case "tool":
		return toolTopicDoc(), true
	case "peer", "peers":
		return peerTopicDoc(), true
	case "all":
		return allTopicsDoc(), true
	default:
		return clihelp.Doc{}, false
	}
}

func sessionsTopicDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf help sessions",
		Version: version.Version,
		Summary: "Tmux session picker, browser, snapshots, and power hooks.",
		Sections: []clihelp.Section{
			{
				Title: "Sessions",
				Rows: []clihelp.Row{
					{Command: "mf open picker", Summary: "Open the graphical radial session picker"},
					{Command: "mf open browser", Summary: "Open the terminal session browser (n to create, r to rename)"},
					{Command: "mf attach session <name>", Summary: "Attach to a named session, creating it if needed"},
					{Command: "mf reload bindings", Summary: "Clean and reapply mf-managed bindings on the live tmux server"},
					{Command: "mf snapshot sessions", Summary: "Save current tmux sessions now"},
					{Command: "mf restore sessions", Summary: "Restore saved tmux sessions now"},
					{Command: "mf restart sessions", Summary: "Restart every live claude, codex, and grok pane and resume"},
					{Command: "mf quickshell list", Summary: "Expose tmux session data for Quickshell"},
					{Command: "mf quickshell select <name>", Summary: "Select a tmux session from Quickshell"},
				},
			},
			{
				Title: "Power & Sleep",
				Rows: []clihelp.Row{
					{Command: "mf watch sleep", Summary: "Checkpoint sessions and durable mirrors on logind PrepareForSleep"},
					{Command: "mf watch battery", Summary: "Safely checkpoint and power off when battery is <= 5% and not charging"},
					{Command: "mf reboot", Summary: "Save sessions + tiled workspace layout, wait for nebula keep, then reboot"},
					{Command: "mf shutdown", Summary: "Save sessions + tiled workspace layout, wait for nebula keep, then shut down"},
				},
			},
		},
	}
}

func spaceTopicDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf help space",
		Version: version.Version,
		Summary: "Hyprland workspace navigator and external display mirroring.",
		Sections: []clihelp.Section{
			{
				Title: "Workspaces",
				Rows: []clihelp.Row{
					{Command: "mf open space", Summary: "Open the Hyprland workspace navigator"},
					{Command: "mf space list", Summary: "Print Hyprland workspaces and windows as JSON"},
					{Command: "mf space new", Summary: "Create and switch to the next free workspace"},
					{Command: "mf space focus <ws> <address>", Summary: "Focus one window on a workspace"},
					{Command: "mf space move <ws> <address>", Summary: "Move one window to a workspace"},
					{Command: "mf space close <ws>", Summary: "Gracefully close every window on a workspace"},
					{Command: "mf space snapshot [--pending]", Summary: "Save the exact Hyprland tiled workspace layout to ~/.mf/state/workspace-layout.json"},
					{Command: "mf space restore [--pending]", Summary: "Restore saved tiled Hyprland workspaces and apps in their exact tiling positions"},
				},
			},
			{
				Title: "Displays",
				Rows: []clihelp.Row{
					{Command: "mf display watch", Summary: "Keep the external screen mirrored to the laptop display"},
					{Command: "mf display status", Summary: "Print the current mirror or pinned workspace state"},
					{Command: "mf display pin <ws>", Summary: "Pin a workspace to the external display (run again to mirror)"},
				},
			},
		},
	}
}

func desktopTopicDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf help desktop",
		Version: version.Version,
		Summary: "Omarchy desktop record, Hyprland rig, themes, plugins, and disk cleaner.",
		Sections: []clihelp.Section{
			{
				Title: "Desktop & Rig",
				Rows: []clihelp.Row{
					{Command: "mf set theme <id> [--from <url>]", Summary: "Switch Omarchy theme and record it"},
					{Command: "mf set font <name>", Summary: "Switch Omarchy font and record it"},
					{Command: "mf set background <path>", Summary: "Switch Omarchy background and record it"},
					{Command: "mf register plugin <id> <source>", Summary: "Record an Omarchy shell plugin (git URL or local path)"},
					{Command: "mf unregister plugin <id>", Summary: "Remove a plugin from the desktop record"},
					{Command: "mf list desktop", Summary: "Print the desktop record as tab-separated rows"},
					{Command: "mf snapshot desktop", Summary: "Record the live Omarchy theme, font, and background"},
					{Command: "mf snapshot rig", Summary: "Save live Hyprland config, shell layout, and personal plugins"},
					{Command: "mf apply desktop", Summary: "Match the machine to the desktop record and install Omarchy hooks"},
					{Command: "mf apply rig", Summary: "Write the rig to ~/.config, install plugins, and apply desktop"},
					{Command: "mf apply theme [<dir>]", Summary: "Apply a committed theme dir onto ~/.config/omarchy/themes/tesseract"},
					{Command: "mf restore desktop", Summary: "Rebuild a new machine from the desktop record and apply keyd"},
				},
			},
			{
				Title: "Disk Cleaner",
				Rows: []clihelp.Row{
					{Command: "mf clean plan", Summary: "Preview reclaimable disk space without deleting"},
					{Command: "mf clean run | mf clean disk", Summary: "Execute the disk cleanup plan"},
					{Command: "mf clean status", Summary: "Print disk usage and cleaner status"},
				},
			},
			{
				Title: "Power Saver",
				Rows: []clihelp.Row{
					{Command: "mf powersaver on", Summary: "Turn continuous animations off immediately"},
					{Command: "mf powersaver off", Summary: "Restore continuous animations (when on AC power)"},
					{Command: "mf powersaver toggle | status", Summary: "Toggle or inspect power saver state"},
				},
			},
		},
	}
}

func toolTopicDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf help tool",
		Version: version.Version,
		Summary: "Settings and keybindings for Grok, Claude, Codex, and Antigravity.",
		Sections: []clihelp.Section{
			{
				Title: "Tool Record",
				Rows: []clihelp.Row{
					{Command: "mf tool list", Summary: "List recorded settings across all agents"},
					{Command: "mf tool snapshot [grok|claude|codex|agy]", Summary: "Capture live agent settings into the record"},
					{Command: "mf tool apply [grok|claude|codex|agy]", Summary: "Write recorded keys back into each agent's config"},
					{Command: "mf tool vim <list|snapshot|apply>", Summary: "Manage vim configuration record"},
				},
			},
			{
				Title: "Agent Settings",
				Rows: []clihelp.Row{
					{Command: "mf tool set grok theme <name>", Summary: "Set Grok theme"},
					{Command: "mf tool set grok vim on|off", Summary: "Toggle Grok vim mode"},
					{Command: "mf tool set grok memory on|off", Summary: "Toggle Grok memory"},
					{Command: "mf tool set grok sidebar on|off", Summary: "Toggle Grok sidebar"},
					{Command: "mf tool set grok prompt-bg <value>", Summary: "Set Grok prompt background"},
					{Command: "mf tool set claude theme <name>", Summary: "Set Claude theme"},
					{Command: "mf tool set claude tui <name>", Summary: "Set Claude TUI mode"},
					{Command: "mf tool set claude permission-mode <name>", Summary: "Set Claude permission mode"},
					{Command: "mf tool set claude skip-permission-prompt on|off", Summary: "Toggle Claude skip-permission prompt"},
					{Command: "mf tool set codex theme <name>", Summary: "Set Codex theme"},
					{Command: "mf tool set agy color-scheme|alt-screen <v>", Summary: "Set Antigravity color scheme or alt-screen"},
					{Command: "mf tool set agy tool-permission|artifact-review <v>", Summary: "Set Antigravity permission or review mode"},
					{Command: "mf tool bind codex <scope> <action> <chords>", Summary: "Bind Codex key chords"},
					{Command: "mf tool unbind codex <scope> <action>", Summary: "Remove a Codex key binding"},
				},
			},
		},
	}
}

func peerTopicDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf help peer",
		Version: version.Version,
		Summary: "Managed tmux sessions, k2so peer tracking, super session, and forking.",
		Sections: []clihelp.Section{
			{
				Title: "Managed Sessions",
				Rows: []clihelp.Row{
					{Command: "mf manage session <name>", Summary: "Mark a session managed (single window, panes side by side)"},
					{Command: "mf start session <dir> [--attach] -- <cmd>", Summary: "Start a managed work session in <dir> and run <cmd>"},
					{Command: "mf add pane <session> [<dir>]", Summary: "Add a pane on the right of a managed session"},
					{Command: "mf enforce row <session>", Summary: "Restore horizontal row layout after split/join/break"},
					{Command: "mf list managed", Summary: "Print the managed sessions record"},
					{Command: "mf ensure super | mf enforce super", Summary: "Ensure the permanent super session and its red borders"},
				},
			},
			{
				Title: "Peers & Forking",
				Rows: []clihelp.Row{
					{Command: "mf fork <session> <position> [<agent>]", Summary: "Fork a peer's agent into this pane (claude, codex, grok, agy)"},
					{Command: "mf list peers [--json]", Summary: "List every managed peer left to right with harness status"},
					{Command: "mf resolve session <pane-id>", Summary: "Print pane's session, managed kind, and pid"},
					{Command: "mf stamp pane <pane-id>", Summary: "Stamp a k2so peer id onto a managed pane"},
					{Command: "mf resolve peer <session> <position>", Summary: "Print the peer id at a managed session position"},
					{Command: "mf resolve pane <pane-id>", Summary: "Print the peer id stamped on a pane"},
					{Command: "mf locate peer <peer-id>", Summary: "Print where a peer sits now"},
				},
			},
		},
	}
}

func allTopicsDoc() clihelp.Doc {
	doc := mainHelpDoc()
	doc.Name = "mf help all"
	for _, sub := range []clihelp.Doc{
		sessionsTopicDoc(),
		spaceTopicDoc(),
		desktopTopicDoc(),
		toolTopicDoc(),
		peerTopicDoc(),
	} {
		doc.Sections = append(doc.Sections, sub.Sections...)
	}
	doc.Hints = []string{"Run `mf <bot> help` or `mf cockpit help` for subsystem commands."}
	return doc
}

func runHelp(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		mainHelpDoc().Render(out)
		return 0
	}
	if len(args) == 1 {
		if doc, ok := topicHelpDoc(args[0]); ok {
			doc.Render(out)
			return 0
		}
	}
	fmt.Fprintf(errOut, "unknown help topic %q (available: sessions, space, desktop, tool, peer, all)\n", strings.Join(args, " "))
	return 1
}
