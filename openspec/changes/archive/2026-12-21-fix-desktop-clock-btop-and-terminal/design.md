## Design & Boundaries

### 1. Top-bar clock left click

- `desktop/omarchy/plugins/tesseract.clock/BarWidget.qml` handles `Qt.RightButton` (`cycleFormat`) and `Qt.MiddleButton` (`omarchy-menu-timezone`) and ignores `Qt.LeftButton`.
- `internal/desktop/rig.go` replaces `addClockClick` with `stripClockClick`, which removes any `"click"` key from `tesseract.clock` entries inside `bar.layout`. Both `rewriteShell` (used by `snapshot rig`) and `applyRig` strip `"click"` so neither a fresh snapshot nor an older saved rig re-introduces a clock click command.

### 2. Durable btop theme

- `internal/desktop/btop.go` adds `applyBtop` to `applySteps` in `internal/desktop/apply.go`, so both `tesseract apply desktop` and `tesseract apply rig` enforce it.
- `applyBtop` ensures `~/.config/btop/themes/current.theme` is a symlink to `~/.local/state/omarchy/current/theme/btop.theme` and updates only the `color_theme` line in `~/.config/btop/btop.conf` to `color_theme = "current"` (creating a minimal file if absent, appending if missing, and preserving all other lines and formatting verbatim).
- When either the symlink or `btop.conf` changes, `applyBtop` runs `omarchy-restart-btop` (best-effort, matching `reloadShell`) so any running `btop` reloads via `SIGUSR2`. It does not invoke `omarchy` CLI subcommands, keeping existing `apply desktop` look-drift invariants intact.

### 3. Transparent Alacritty/tmux background with solid text

- Live diagnosis shows two causes:
  1. `/usr/share/omarchy/bin/omarchy-theme-set-tmux` sets `window-style "fg=#ffffff,bg=#000000"` and `window-active-style "fg=#ffffff,bg=#000000"` on every `omarchy theme set`. Because `theme/alacritty.toml` has `transparent_background_colors = false` (needed to keep the `#ffffff` selection bar opaque), Alacritty paints cells carrying tmux's explicit `bg=#000000` (`SGR 48;2;0;0;0`) at alpha `1.0` instead of `window.opacity = 0.0`.
  2. `~/.tesseract/rig/hypr/hyprland.lua` applies `opacity = "0.80 0.80"` to terminal classes (and Omarchy's default `o.transparent_window` applies `0.985 0.96`), which fades the entire window including text and glyphs.
- Fixes:
  - Set `window-style "fg=#ffffff,bg=default"` and `window-active-style "fg=#ffffff,bg=default"` in `theme/tmux.conf` and restore them in `theme/hooks/tesseract-theme` (which runs after `omarchy-theme-set-tmux` on `theme-set`), and default them to `bg=default` in `tmux/tmux.conf.d/90-theme.conf`.
  - Keep `theme/alacritty.toml` at `window.opacity = 0.0`, `transparent_background_colors = false`, `font.size = 7`, and `#ffffff`/`#000000` selection colors.
  - Set `opacity = "1.0 override 1.0 override"` on terminal classes in `~/.tesseract/rig/hypr/hyprland.lua` (and `hyprland.conf`).
  - Have `applyRig` track whether `copyTree` modified `~/.config/hypr` and reload Hyprland (checking `hyprctl configerrors`) when rig Hyprland files changed even if `hyprland.lua` already carried the guard line.
- Trade-off: `desktop` commands remain compliant with the rule that they do not touch tmux directly; tmux styling lives in `theme/tmux.conf`, `tmux/tmux.conf.d/90-theme.conf`, and the `theme-set` hook `theme/hooks/tesseract-theme`.
