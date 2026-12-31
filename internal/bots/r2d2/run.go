// Package r2d2 is the Millennium Falcon tooling bot (formerly c3po).
package r2d2

import (
	"os"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/ast"
	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/internal/scout"
)

// Run executes an r2d2 tooling command (mf r2d2 <args...>).
// Performance fast path (PF-7): `mf r2d2 ast hook` bypasses scout's XDG
// migration and usage-journal machinery to stay well within its < 15 ms p95 budget.
func Run(args []string) int {
	if len(args) >= 2 && args[0] == "ast" && args[1] == "hook" {
		return ast.Run(args[1:], os.Stdout, os.Stderr)
	}
	return scout.Main(append([]string{"r2d2"}, args...))
}
