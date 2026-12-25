package scout

import (
	"fmt"
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/ast"
)

const helpText = `mf r2d2 runs these apps.

Usage:
  mf r2d2 ast [args...]
  mf r2d2 clippy [text...]
  mf r2d2 deport list|<port>
  mf r2d2 dirt [<path>]
  mf r2d2 gcal [args...]
  mf r2d2 gmail [args...]
  mf r2d2 idealake [args...]
  mf r2d2 mess [tidy [add <path> [-b <branch>]]]
  mf r2d2 notify [-u <urgency>] heading "<title>" body "<message>"
  mf r2d2 pass <vault> <item> [args...]
  mf r2d2 slack [args...]
  mf r2d2 tunnel add|remove|list|start|stop|status|logs|run
  mf r2d2 version [bump patch|minor|major | check [--root <dir>]]
  mf r2d2 usage [prefix]
  mf r2d2 help [-f <category> [feature]]

`

const helpFoot = `mf r2d2 help -f <category> explains that category.
mf r2d2 help -f ast <feature> explains one ast command.
`

const appText = `apps:
  ast       AST-aware edits, trace, and the agent boundary
  clippy    copy a multiline text to the clipboard
  deport    free a safe external port
  dirt      every dirty git repository under home or one path
  gcal      Google Calendar across presets
  gmail     Gmail send, list, spam clean, and the hourly timer
  idealake  ideas by topic, ranked by meaning
  mess      linked worktrees to tidy, and what is blocked until then
  notify    send an omarchy-shell toast
  pass      1Password vaults and items
  slack     Slack messages across presets
  tunnel    Cloudflare Tunnel routes for ryangerardwilson.com
`

func writeHelp(w io.Writer) {
	fmt.Fprint(w, helpText)
	fmt.Fprint(w, appText)
	fmt.Fprint(w, helpFoot)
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
