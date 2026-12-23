# Proposal: Add DOOM to the app radial

## Problem
DOOM Retro is installed on the machine, but launching or focusing it requires opening a separate launcher or terminal instead of using tesseract's Apps radial menu (`desktop/quickshell/omarchy-launcher/apps.json`).

## Outcome
Users can launch or focus DOOM directly from tesseract's Apps radial menu on the active workspace, with the FluidR3 MIDI soundfont active.

## Scope
- Add a `DOOM` entry to `desktop/quickshell/omarchy-launcher/apps.json` invoking `@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom`.
- Add `doom` launch-or-focus handling to `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` (preferring `@HOME@/.local/bin/doom` and falling back to `/usr/bin/doomretro` with `SDL_SOUNDFONTS=/usr/share/soundfonts/FluidR3_GM.sf2`).
- Add test assertions in `install_test.go` verifying both the `apps.json` entry and `launch-or-focus.sh` support.

## Non-goals
- Adding a dedicated Hyprland hotkey for DOOM.
- Installing DOOM Retro or WAD packages from `install.sh`.
