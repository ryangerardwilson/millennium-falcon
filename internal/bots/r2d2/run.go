// Package r2d2 is the Millennium Falcon tooling bot (formerly c3po).
package r2d2

import "github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/internal/scout"

// Run executes an r2d2 tooling command (mf r2d2 <args...>).
func Run(args []string) int {
	return scout.Main(append([]string{"r2d2"}, args...))
}
