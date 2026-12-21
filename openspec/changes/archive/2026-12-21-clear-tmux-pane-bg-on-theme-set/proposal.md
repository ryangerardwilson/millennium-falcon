## Why

Even after commit `7564779` restored tmux `window-style` and `window-active-style` to `bg=default`, the live `omarchy-tmux` Alacritty window stays pitch black while non-tmux Alacritty windows (`omarchy-terminal`) show the desktop background clearly.

Live inspection of `omarchy-theme-set-tmux` and raw tmux client output shows the missed root cause: on every `omarchy theme set`, `omarchy-theme-set-tmux` runs `sync_tmux_pane_colors()`, which writes `omarchy-theme-osc` (including OSC 11 `\033]11;#000000\007`) directly to every live tmux pane PTY (`/dev/pts/*`). Tmux records that per-pane dynamic background (`#{pane_bg} = #000000`) independently of `window-style` and emits explicit `\x1b[48;2;0;0;0m` on every empty cell. Because `theme/alacritty.toml` keeps `transparent_background_colors = false` (so the `#ffffff` selection bar stays opaque), Alacritty paints those explicit-background cells solid black instead of applying `window.opacity = 0.0`. In addition, `theme/hooks/tesseract-theme` did not run `tmux refresh-client` after restoring options, and non-interactive `install.sh` runs `omarchy theme set tesseract` without waiting for the detached background hook to run.

## What Changes

- Update `theme/hooks/tesseract-theme` so when `tesseract` is applied it restores `window-style` and `window-active-style` to `fg=#ffffff,bg=default`, writes OSC 111 (`\033]111\007`) to every live tmux pane PTY under `/dev/pts/*` to reset `#{pane_bg}` back to `default`, waits briefly for tmux to consume the OSC 111 writes, and runs `tmux refresh-client` for every attached client.
- Update `install.sh` (`install_omarchy_theme`) to invoke the installed `tesseract-theme` hook directly after `omarchy theme set tesseract` so non-interactive installs restore tmux pane transparency immediately without racing Omarchy's detached background hook.
- Add regression tests verifying against a real isolated tmux server that `theme/hooks/tesseract-theme` clears both `window-style`/`window-active-style` and OSC 11 `pane_bg` back to `default` (removing `\x1b[48;2;0;0;0m` while preserving solid foreground text and opaque `#ffffff`/`#000000` copy-mode selection), and verifying `install.sh` invokes `tesseract-theme` after activating the theme.

## Scope & Non-Goals

- Scope: `openspec/specs/desktop/spec.md`, `theme/hooks/tesseract-theme`, `install.sh`, `internal/desktop/theme_test.go`, and `install_test.go`.
- Non-goals: editing `/usr/share/omarchy`, changing `theme/alacritty.toml` (`window.opacity = 0.0`, `transparent_background_colors = false`, `font.size = 7`, `#ffffff`/`#000000` selection colors), altering Hyprland blur or opacity rules, restarting running Alacritty windows, or killing tmux sessions.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: specify that the Tesseract `theme-set` hook clears tmux `window-style`, `window-active-style`, and per-pane OSC 11 backgrounds (`pane_bg`) and refreshes attached tmux clients so Alacritty default-background cells remain transparent.

## Impact

- `theme/hooks/tesseract-theme`
- `install.sh`
- `internal/desktop/theme_test.go`
- `install_test.go`
