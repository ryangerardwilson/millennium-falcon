package desktop

import (
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/tool"
)

// applyGrok ensures bare `grok` runs the single tesseract-managed Grok Build
// CLI (~/.grok/bin/grok) when present, and turns off a missing Grok sidebar key.
func applyGrok(_ Record, _ io.Writer) error {
	home := homeDir()
	if err := tool.EnsureGrokLauncher(home); err != nil {
		return err
	}
	if err := tool.EnsureGrokSidebarOff(home); err != nil {
		return err
	}
	all := []string{"grok", "claude", "codex", "agy"}
	if err := tool.EnsureL337MCP(home, all); err != nil {
		return err
	}
	return tool.EnsureC3poAstHooks(home, all)
}
