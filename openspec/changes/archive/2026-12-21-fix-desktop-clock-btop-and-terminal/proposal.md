## Why

Three live desktop regressions affect daily work:

1. Left-clicking the top-bar `tesseract.clock` widget opens Crusade because `snapshot rig` injects a `click` command onto the clock entry and `BarWidget.qml` executes `click` on left click. Clicking the clock should do nothing while keeping right-click format cycling, middle-click timezone selection, and the `Super+C`/`Super+X` Crusade keybindings intact.
2. `btop` falls back to its built-in `"Default"` palette even though `~/.config/btop/themes/current.theme` points at the live tesseract `btop.theme`, because `~/.config/btop/btop.conf` has `color_theme = "Default"` and tesseract's desktop apply path never reconciles it.
3. Normal Alacritty/tmux terminals appear opaque pitch black with faded text: `omarchy-theme-set-tmux` sets `window-style` and `window-active-style` to explicit `bg=#000000`, which Alacritty paints solid opaque when `transparent_background_colors = false`, and the rig's Hyprland rule fades whole terminal windows (including glyphs) with `opacity = "0.80 0.80"`.

## What Changes

- Remove left-click command execution from `desktop/omarchy/plugins/tesseract.clock/BarWidget.qml` while keeping right-click format cycling and middle-click timezone selection.
- Stop injecting `click` onto `tesseract.clock` in `internal/desktop/rig.go`, and strip any stale `click` setting on `tesseract.clock` during `snapshot rig` and `apply rig`.
- Reconcile `btop` during desktop apply (`apply desktop` and `apply rig`): set `color_theme = "current"` in `~/.config/btop/btop.conf` (leaving all other btop settings intact), ensure `~/.config/btop/themes/current.theme` points at `~/.local/state/omarchy/current/theme/btop.theme`, and signal running `btop` to reload when changed.
- Reload Hyprland in `apply rig` when copied rig files under `~/.config/hypr` change and `hyprland.lua` already has the guard line.
- Keep tmux pane backgrounds transparent (`bg=default`) in `theme/tmux.conf`, `tmux/tmux.conf.d/90-theme.conf`, and `theme/hooks/tesseract-theme` so Alacritty's `[window] opacity = 0.0` shows the desktop through empty cells while `transparent_background_colors = false` keeps the opaque white selection bar and solid text; update the rig's Hyprland terminal rule to `opacity = "1.0 override 1.0 override"` so Hyprland does not fade terminal text.

## Scope & Non-Goals

- Scope: `desktop` spec, `internal/desktop`, `desktop/omarchy/plugins/tesseract.clock`, `theme/tmux.conf`, `theme/hooks/tesseract-theme`, `tmux/tmux.conf.d/90-theme.conf`, and the operator's `~/.tesseract/rig` files.
- Non-goals: changing `Super+C`/`Super+X` Crusade bindings, modifying `/usr/share/omarchy`, changing `theme/alacritty.toml` font size (`7`) or white selection colors, or bypassing `gitgate` / running `install.sh`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: left-clicking `tesseract.clock` does nothing and `snapshot rig`/`apply rig` strip any clock `click` setting; desktop apply keeps `btop` pointed at the `current` Omarchy theme; `apply rig` reloads Hyprland when rig Hyprland files change.

## Impact

- `desktop/omarchy/plugins/tesseract.clock/BarWidget.qml`
- `internal/desktop/apply.go`, `internal/desktop/btop.go`, `internal/desktop/rig.go`, `internal/desktop/rig_test.go`, `internal/desktop/btop_test.go`
- `theme/tmux.conf`, `theme/hooks/tesseract-theme`, `tmux/tmux.conf.d/90-theme.conf`
- `~/.tesseract/rig/omarchy/shell.json`, `~/.tesseract/rig/hypr/hyprland.lua`, `~/.tesseract/rig/hypr/hyprland.conf`
