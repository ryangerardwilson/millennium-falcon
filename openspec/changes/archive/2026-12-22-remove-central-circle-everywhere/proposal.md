# Proposal: remove-central-circle-everywhere

## Why

The dark-glass central circle (`nucleus` in `TesseractField.qml` and `MusicaNucleus` in the Super+T launcher's `tmux` radial) visually interrupts the center of the 4D rotating hypercube and splits the session title and status line in the Super+T view. Removing the central circle everywhere leaves the 4D tesseract clean and unobstructed in the background, Musica center, and screensaver, and lets the Super+T `tmux` view use the same clean centered typography stack as the other radial views.

## What Changes

- Remove the `nucleus` dark-glass circle (`id: nucleus`, `nucleusGlowSprite`, `nucleusRatio`, and its `step()` updates) from `TesseractField.qml` in `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`, keeping the soft ambient radial `coreBloom` behind the 4D hypercube.
- Remove `MusicaNucleus` (`radialNucleus`), `panel.nucleusRadius`, and the split `tmux`-only title/status text items from `desktop/quickshell/omarchy-launcher/shell.qml`, letting `centerStack` render the centered title, accent bar, and status line for `tmux` as well as the other radial views.
- Update `screensaver_test.go` to verify no central circle (`id: nucleus` or `MusicaNucleus {`) is rendered across `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`.

## Non-goals

- Removing the soft ambient `coreBloom` glow behind the 4D hypercube.
- Changing `TesseractField`'s 4D rotation, orbital shells, 32-band beat animation, or `MatrixRain`.

## Affected Capabilities

- `desktop`
