# Proposal: unify-tesseract-orrery-and-gpu-rain

## Why

The screensaver (`omarchy-screensaver`) now runs a silky 60fps GPU scene-graph 4D Tesseract orrery (`TesseractField.qml`) and GPU glyph-atlas `MatrixRain.qml`, while the desktop background (`musica-underlay`) and the Super+T launcher / Musica center (`omarchy-launcher`) still run the older CPU-heavy `MusicaOrbit.qml` (`PathPolyline` re-tessellation every frame) and software `Canvas` `MatrixRain.qml`, with slightly different central glass circle sizes and vertical centers across screens. In addition, Musica's beat-based visualization only drives the orbital shells and nucleus, not the 4D tesseract polygon itself.

## What Changes

- Upgrade `TesseractField.qml` so:
  - Its central dark-glass circle sits at the exact viewport center `(width / 2, height / 2)` with a unified resting radius (`0.056 * side`, matching `Super+T`'s `MusicaNucleus`), with optional subtle drift only when enabled.
  - Live `musica` frames and beats drive the **4D tesseract polygon itself** in addition to the orbital shells and nucleus: 1-to-1 32-edge to 32-band audio spectrum mapping, 16-vertex paired-band radial elastic displacement, 4D perspective `wDist` bass-punch telescoping and hypercube scale surge on kicks, frequency-coupled 4D rotation surges, and kick-triggered vertex spark cascades.
- Ship the same GPU `TesseractField.qml` and GPU `MatrixRain.qml` across `desktop/quickshell/omarchy-screensaver`, `desktop/quickshell/musica-underlay`, and `desktop/quickshell/omarchy-launcher`.
- Update `desktop/quickshell/musica-underlay/shell.qml` to load `TesseractField.qml` full-bleed (`anchors.fill: parent`) so the background displays the exact same animation centered identically to Musica and Super+T.
- Update `desktop/quickshell/omarchy-launcher/MusicaCenter.qml` to render `TesseractField` full-bleed centered at `(width / 2, height / 2)`, and update `desktop/quickshell/omarchy-launcher/shell.qml` so `panel.nucleusRadius` uses the identical `0.056 * shortSide` formula.
- Extend `screensaver_test.go` to verify all three surfaces install GPU `TesseractField.qml` and GPU `MatrixRain.qml` (no software `Canvas`), aligned central circle sizing (`0.056`), and 32-band polygon beat reactivity.

## Non-goals

- Changing `musica serve` IPC protocol, keybindings, or cassette/download overlays.
- Modifying `SpaceStage` / `SpaceNavigator` or non-launcher plugins (`piano-scales`, `alto-singer`).

## Affected Capabilities

- `desktop`
