# Proposal: Hidden centered tesseract.audio plugin with sink port support

## Why
1. `omarchy.audio` displays an icon in the top bar and anchors its popup card to the top-right bar edge. On Tesseract, audio belongs in the `Super+A` app radial (`AUDIO`) and `Super+Ctrl+A` shortcut without cluttering the top bar, and should open centered on screen like `tesseract.bluetooth` and `tesseract.network`.
2. On laptops whose built-in analog codec exposes Speakers and 3.5mm Headphones as separate ports on a single PipeWire sink (`Built-in Audio Analog Stereo`), stock `omarchy.audio` only lists sinks — so connected 3.5mm jack headphones do not appear as an output option and cannot be switched against speakers.

## What Changes
- Add `desktop/omarchy/plugins/tesseract.audio/` cloned from Omarchy 4.6.0's `omarchy.audio` (`"clonedFrom": "omarchy.audio"`):
  - Hide the top-bar `BarIconButton` (`visible: false`, `0x0`).
  - Center the `KeyboardPanel` on screen (`centerOnBar: true`, `gap` centered vertically using `barThickness`, avoiding the `availableCardHeight`/`gap` binding loop).
  - Query `pactl -f json list sinks` to expand multi-port sinks into selectable port rows (`Headphones`, `Speakers`) and switch ports via `pactl set-sink-port`, while preserving Omarchy's default sink/source/stream controls.
- Update `install.sh` (`install_desktop`) to sync `desktop/omarchy/plugins/tesseract.*` into `~/.config/omarchy/plugins/` and notify `omarchy-shell` to rescan plugins when running.
- Add tests in `install_test.go` verifying `tesseract.audio` manifest/panel contract and installation.
