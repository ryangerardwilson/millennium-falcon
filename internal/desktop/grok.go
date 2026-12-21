package desktop

import (
	"io"

	"github.com/ryangerardwilson/tesseract/internal/tool"
)

// applyGrok ensures bare `grok` runs the single tesseract-managed Grok Build
// CLI (~/.grok/bin/grok) when present.
func applyGrok(_ Record, _ io.Writer) error {
	return tool.EnsureGrokLauncher(homeDir())
}
