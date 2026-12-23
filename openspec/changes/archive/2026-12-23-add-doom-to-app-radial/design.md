# Design: Add DOOM to the app radial

- Follows the existing `launch-or-focus.sh` pattern used by `Files`, `1Password`, `Grok Bot`, and `RAWmakase` in `desktop/quickshell/omarchy-launcher/apps.json`:
  - `name`: `"DOOM"`
  - `exec`: `"@HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh doom"`
  - `color`: `"#ef4444"`
  - `tags`: `"doom doomretro retro game fps shooter classic"`
- `launch-or-focus.sh doom` targets the active workspace (`active_workspace`), matches an existing DOOM Retro window by Hyprland class/initialClass (`doomretro` / `doom retro`), title (`*doom retro*`), or process command line (`doomretro` / `@HOME@/.local/bin/doom`), and otherwise launches `@HOME@/.local/bin/doom` (falling back to `env SDL_SOUNDFONTS=/usr/share/soundfonts/FluidR3_GM.sf2 /usr/bin/doomretro`) via `uwsm-app`.
- Keeps `@HOME@` placeholders in tracked repo files so `desktop_privacy_test.go` and `install_test.go` privacy checks stay green.
