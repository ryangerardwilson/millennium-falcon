package desktop

import (
	"fmt"
	"io"

	"github.com/ryangerardwilson/millennium-falcon/internal/assets"
)

// applyAlacritty writes the embedded personal Alacritty configuration to
// ~/.config/alacritty/alacritty.toml when missing or changed.
func applyAlacritty(_ Record, _ io.Writer) error {
	if err := assets.WriteAlacritty(configDir()); err != nil {
		return fmt.Errorf("install alacritty config: %w", err)
	}
	return nil
}

// applyZathura writes the embedded personal Zathura configuration to
// ~/.config/zathura/zathurarc when missing or changed.
func applyZathura(_ Record, _ io.Writer) error {
	if err := assets.WriteZathura(configDir()); err != nil {
		return fmt.Errorf("install zathura config: %w", err)
	}
	return nil
}
