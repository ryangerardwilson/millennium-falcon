// Package cli is the k2so command. k2so is the harness: it launches Claude
// Code, Codex, and Grok Build, and it brokers the writes those agents make.
// Tool commands stay in r2d2.
package cli

import (
	"fmt"
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/harness"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/version"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/clihelp"
)

func helpDoc() clihelp.Doc {
	return clihelp.Doc{
		Name:    "mf k2so",
		Version: version.Version,
		Summary: "Security harness for Claude Code, Codex, Grok Build, and Antigravity.",
		Usage:   []string{"mf k2so <command> [args...]"},
		Sections: []clihelp.Section{
			{
				Title: "Commands",
				Rows: []clihelp.Row{
					{Command: "claude|codex|grok|agy [args...]", Summary: "Start that agent inside a confined Session"},
					{Command: "fork <session> <position> [<agent>]", Summary: "Fork a peer, or fork into claude, codex, grok, or agy"},
					{Command: "harness [args...]", Summary: "Broker inside a Session, or setup outside"},
					{Command: "version", Summary: "Print the installed version"},
					{Command: "help", Summary: "Show this help"},
				},
			},
		},
		Hints: []string{
			"Tool commands such as `ast` and `gmail` live on `mf r2d2`; skills and looptab live in `mf cockpit`.",
		},
	}
}

// Run is the k2so command.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[1] == "help" || args[1] == "-h" || args[1] == "--help" {
		helpDoc().Render(stdout)
		return 0
	}
	switch args[1] {
	case "version", "--version", "-v":
		fmt.Fprintln(stdout, version.String())
		return 0
	case "harness":
		return harness.Run(args[2:], stdout, stderr)
	case "claude", "codex", "grok", "agy":
		return harness.Agent(args[1])(args[2:], stdout, stderr)
	case "fork":
		return harness.Fork(args[2:], stdout, stderr)
	case "__confine":
		return harness.ConfineMain(args[2:], stderr)
	default:
		fmt.Fprintf(stderr, "mf k2so: unknown command %q\n\n", args[1])
		helpDoc().Render(stderr)
		return 2
	}
}
