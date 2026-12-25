package scout

import (
	"fmt"
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/ast"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/internal/version"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
)

func helpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf r2d2",
		Version: version.Version,
		Summary: "Millennium Falcon tooling bot.",
		Usage:   []string{"mf r2d2 <app> [args...]"},
		Sections: []clihelp.Section{
			{
				Title: "Apps",
				Rows: []clihelp.Row{
					{Command: "ast [args...]", Summary: "AST-aware edits, trace, and the agent boundary"},
					{Command: "clippy [text...]", Summary: "Copy multiline text to the clipboard"},
					{Command: "deport list|<port>", Summary: "Free a safe external port"},
					{Command: "dirt [<path>]", Summary: "Every dirty git repository under home or one path"},
					{Command: "gcal [args...]", Summary: "Google Calendar across presets"},
					{Command: "gmail [args...]", Summary: "Gmail send, list, spam clean, and the hourly timer"},
					{Command: "idealake [args...]", Summary: "Ideas by topic, ranked by meaning"},
					{Command: "mess [tidy [add <path>]]", Summary: "Linked worktrees to tidy, and what is blocked until then"},
					{Command: "notify [-u <level>] heading ... body", Summary: "Send an omarchy-shell toast"},
					{Command: "pass <vault> <item> [args...]", Summary: "1Password vaults and items"},
					{Command: "slack [args...]", Summary: "Slack messages across presets"},
					{Command: "tunnel <add|remove|list|start|stop>", Summary: "Cloudflare Tunnel routes for ryangerardwilson.com"},
				},
			},
			{
				Title: "Meta",
				Rows: []clihelp.Row{
					{Command: "version [bump|check]", Summary: "Print, bump, or verify the release version"},
					{Command: "usage [prefix]", Summary: "Inspect recorded command usage"},
					{Command: "help [-f <category> [feature]]", Summary: "Show help for an app or one ast command"},
				},
			},
		},
		Hints: []string{
			"Run `mf r2d2 help -f <app>` for full app help.",
			"Run `mf r2d2 help -f ast <feature>` for one ast command.",
		},
	}
}

func writeHelp(w io.Writer) {
	helpDoc().Render(w)
}

func helpArgs(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		writeHelp(stdout)
		return 0
	}
	if args[0] != "-f" || len(args) > 3 {
		return helpUsage(stderr)
	}
	if len(args) == 1 {
		return helpUsage(stderr)
	}
	feature := ""
	if len(args) == 3 {
		feature = args[2]
	}
	return helpCategory(args[1], feature, stdout, stderr)
}

func helpUsage(stderr io.Writer) int {
	fmt.Fprintln(stderr, "usage: mf r2d2 help -f <category> [feature]")
	writeHelp(stderr)
	return 2
}

func helpCategory(cat, feature string, stdout, stderr io.Writer) int {
	if cat == "ast" {
		return helpAst(feature, stdout, stderr)
	}
	run, ok := apps[cat]
	if !ok {
		fmt.Fprintf(stderr, "unknown category %q\n", cat)
		writeHelp(stderr)
		return 2
	}
	return helpScout(feature, run, stdout, stderr)
}

func helpScout(feature string, run runFunc, stdout, stderr io.Writer) int {
	if feature != "" {
		fmt.Fprintf(stderr, "unknown feature %q\n", feature)
		writeHelp(stderr)
		return 2
	}
	return run([]string{"help"}, stdout, stderr)
}

func helpAst(feature string, stdout, stderr io.Writer) int {
	if ast.Help(feature, stdout) {
		return 0
	}
	fmt.Fprintf(stderr, "unknown feature %q\n", feature)
	ast.Help("", stderr)
	return 2
}
