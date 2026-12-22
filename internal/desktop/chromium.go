package desktop

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ryangerardwilson/tesseract/internal/assets"
)

// applyChromium installs the embedded tesseract Chrome extension, managed
// policy templates, and ensure script, then runs the ensure script to repair
// Chrome flags, CRX3 packaging, and managed policies while preserving Omarchy
// policies (color.json, omarchy.json, omarchy-extensions.json).
func applyChromium(_ Record, _ io.Writer) error {
	home := homeDir()
	appDir := filepath.Join(home, ".tesseract", "app")
	binDir := filepath.Join(home, ".tesseract", "bin")
	if err := assets.WriteChromium(appDir, binDir); err != nil {
		return fmt.Errorf("install chromium assets: %w", err)
	}
	script := filepath.Join(binDir, "tesseract-ensure-chromium")
	cmd := exec.Command(script)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(out.String())
		if msg != "" {
			return fmt.Errorf("tesseract-ensure-chromium: %w: %s", err, msg)
		}
		return fmt.Errorf("tesseract-ensure-chromium: %w", err)
	}
	return nil
}
