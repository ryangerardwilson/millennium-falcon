// Package crusade is Cockpit's absorbed Jobs-to-Be-Done outcome, checklist,
// calendar, box, and NLP trainer subsystem.
package crusade

import (
	"io"

	crusadecli "github.com/ryangerardwilson/millennium-falcon/internal/cockpit/crusade/internal/cli"
)

// Run executes a Crusade command inside Cockpit.
func Run(args []string, stdout, stderr io.Writer) int {
	return crusadecli.Run(args, stdout, stderr)
}
