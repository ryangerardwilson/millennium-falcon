# Proposal: upgrade-screensaver-animation

## Why

The desktop background (`musica-underlay`) runs a rich, music-reactive 3D orbital animation (`MusicaOrbit`) layered over reactive `MatrixRain`, while `desktop/quickshell/omarchy-screensaver` only displays a static circular clock plate with a single second sweep, dim non-reactive matrix rain, four circular bottom meters, and a single `PanelWindow` that does not cover additional monitors. The screensaver feels dull compared to the desktop behind it.

## What Changes

- Add `desktop/quickshell/omarchy-screensaver/TesseractField.qml`: a full-stage monochrome 4D rotating tesseract (16-vertex, 32-edge hypercube with multi-plane 4D rotation, 4D→3D→2D double perspective projection, depth-sorted luminous edges and vertices, subtle smoked-glass facets, and autonomous edge-hopping energy pulses) nested inside precessing 3D gyroscopic orbital shells with orbiting electrons, a 3D perspective starfield, warm breathing core bloom, and expanding harmonic ripple rings.
- Upgrade `desktop/quickshell/omarchy-screensaver/MatrixRain.qml` with the `drive` property from `musica-underlay` so music kicks surge drop speed, tail length, and brightness.
- Add `desktop/quickshell/omarchy-screensaver/CornerTicks.qml` for clean monochrome viewport framing matching the rest of the tesseract Quickshell surfaces.
- Redesign `desktop/quickshell/omarchy-screensaver/shell.qml`:
  - Cover every connected screen via `Variants { model: Quickshell.screens }` while keeping armed dismissal on any key, pointer move, click, or wheel event.
  - Connect passively to `$XDG_RUNTIME_DIR/musica/control.sock` (`watch\n`) using the same non-intrusive socket and kick-decay loop as `musica-underlay`, driving `TesseractField`, `MatrixRain`, and an optional now-playing track caption.
  - Replace the center opaque clock plate and bottom meter circles with an unobstructed hero center stage and sleek borderless floating HUD blocks (clock + date + AI count + optional track at bottom-left; WorldClock/SystemVitals-style borderless CPU/MEM/DSK/BAT strip at bottom-right) with subtle slow burn-in drift.
- Add `screensaver_test.go` verifying the installed screensaver files, multi-screen coverage, 4D tesseract animation, music reactivity, and absence of environment leaks.

## Non-goals

- Starting, stopping, or sending playback keys to `musica serve`.
- Changing `status.sh` JSON schema or Hyprland/hypridle launch scripts.
- Modifying `musica-underlay` or `omarchy-launcher`.

## Affected Capabilities

- `desktop`
