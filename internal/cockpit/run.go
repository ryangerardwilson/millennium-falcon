// Package cockpit is the Millennium Falcon operator terminal (formerly r2d2,
// absorbing crusade and km configuration; website copy management lives in mf c3po).
package cockpit

import (
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/cli"
)

// Run executes `mf cockpit <args...>`.
func Run(args []string, stdout, stderr io.Writer) int {
	return cli.Run(append([]string{"cockpit"}, args...), stdout, stderr)
}
