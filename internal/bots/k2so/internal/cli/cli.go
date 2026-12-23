// Package cli is the k2so command. k2so is the harness: it launches Claude
// Code, Codex, and Grok Build, and it brokers the writes those agents make.
// Tool commands stay in c3po.
package cli

import (
	"fmt"
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/harness"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/version"
)

const helpText = `k2so
the harness for Claude Code, Codex, Grok Build, and Antigravity

  k2so version
    print the version
  k2so help
    print this help
  k2so harness ...
    the broker, from inside a Session, and its setup outside
  k2so claude|codex|grok|agy [args...]
    start that agent inside a confined Session
  k2so fork <session> <position> [<agent>]
    fork a peer, or fork into claude, codex, grok, or agy

Tool commands such as ast, gmail, and skills stay on c3po.
`

// Run is the k2so command.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) < 2 || args[1] == "help" || args[1] == "-h" || args[1] == "--help" {
		fmt.Fprint(stdout, helpText)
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
		fmt.Fprintf(stderr, "k2so: unknown command %q\n", args[1])
		fmt.Fprint(stderr, helpText)
		return 2
	}
}
