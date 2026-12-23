## ADDED Requirements

### Requirement: The app radial launches or focuses DOOM
The installed `desktop/quickshell/omarchy-launcher/apps.json` SHALL include a `DOOM` entry whose `exec` runs `@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom`.

`desktop/quickshell/omarchy-launcher/launch-or-focus.sh` SHALL accept `doom`, target the active workspace, focus an existing DOOM Retro window when one is already open, and otherwise launch DOOM via `@HOME@/.local/bin/doom` (falling back to `/usr/bin/doomretro` with `SDL_SOUNDFONTS=/usr/share/soundfonts/FluidR3_GM.sf2`).

#### Scenario: DOOM entry launches or focuses DOOM Retro
- **GIVEN** `desktop/quickshell/omarchy-launcher/apps.json` and `desktop/quickshell/omarchy-launcher/launch-or-focus.sh` are installed
- **WHEN** the user selects `DOOM` from tesseract's app radial
- **THEN** it MUST invoke `@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom`
- **AND** `launch-or-focus.sh doom` MUST focus an existing DOOM Retro window if open, or launch DOOM on the active workspace
