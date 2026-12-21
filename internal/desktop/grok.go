package desktop

import (
	"io"

	"github.com/ryangerardwilson/tesseract/internal/tool"
)

// applyGrok ensures bare `grok` runs the single tesseract-managed Grok Build
// CLI (~/.grok/bin/grok) when present.
func applyGrok(_ Record, _ io.Writer) error {
	home := homeDir()
	if err := tool.EnsureGrokLauncher(home); err != nil {
		return err
	}
	return tool.EnsureL337MCP(home, []string{"grok", "claude", "codex", "agy"})
}
