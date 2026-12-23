// Package xl is the r2d2 xl spreadsheet.
package xl

import (
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/xl/internal/cli"
)

// Run executes the spreadsheet. Arguments are the ones after "xl".
func Run(args []string, stdout, stderr io.Writer) int {
	return cli.NewRunner(stdout, stderr).Run(args)
}
