// Package k2so is the Millennium Falcon security harness bot.
package k2so

import (
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/k2so/internal/cli"
)

// Run executes a k2so security harness command (mf k2so <args...>).
func Run(args []string, stdout, stderr io.Writer) int {
	return cli.Run(append([]string{"k2so"}, args...), stdout, stderr)
}
