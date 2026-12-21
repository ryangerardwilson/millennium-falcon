## Design & Boundaries

### Root cause in the live rendering stack

1. Alacritty 0.17 applies `[window] opacity = 0.0` only to cells with the default background when `[colors] transparent_background_colors = false`. Keeping `transparent_background_colors = false` is required so explicit fills (the `#ffffff` selection bar and tmux copy-mode `mode-style "bg=#ffffff,fg=#000000"`) stay opaque while text stays solid (`opacity = "1.0 override 1.0 override"` in Hyprland).
2. `/usr/bin/omarchy-theme-set` runs `omarchy-theme-set-tmux` synchronously in `visible_theme_commands`. `omarchy-theme-set-tmux` sets global `window-style` / `window-active-style` to `fg=#ffffff,bg=#000000` **and** writes `omarchy-theme-osc` (`\033]11;#000000\007`, among other OSC sequences) directly to every live pane's `/dev/pts/*`.
3. Tmux stores OSC 11 as per-pane `#{pane_bg} = #000000` and emits explicit `\x1b[48;2;0;0;0m` on every cell in that pane even after `window-style` and `window-active-style` return to `bg=default`.

### Fix design

- **`theme/hooks/tesseract-theme`**:
  - Keeps existing guard `[[ ${1:-} == "tesseract" ]] || exit 0`, login-theme install, and Chromium ensure steps.
  - When a tmux server is running (`tmux list-sessions`), resets global `window-style` and `window-active-style` to `fg=#ffffff,bg=default`.
  - Iterates over deduplicated pane PTYs from `tmux list-panes -a -F '#{pane_tty}'`, writing OSC 111 (`\033]111\007`, Reset Dynamic Background Color) to every writable `/dev/pts/*`. Writing unconditionally queues behind `omarchy-theme-set-tmux`'s OSC 11 in the same PTY FIFO, avoiding a race where tmux has not yet parsed OSC 11 when the hook queries `#{pane_bg}`.
  - Polls `tmux list-panes -a -F '#{pane_bg}'` briefly (up to 10 × 20ms = 200ms) until all panes report `default`, so tmux finishes consuming the PTY writes before redrawing.
  - Runs `tmux refresh-client -t "$client"` for every client reported by `tmux list-clients -F '#{client_name}'` so already-open Alacritty windows repaint immediately without restart.
- **`install.sh` (`install_omarchy_theme`)**:
  - When `omarchy theme set tesseract` runs without a TTY, `/usr/bin/omarchy-theme-set` finishes `omarchy-theme-set-tmux` synchronously but runs `omarchy-hook theme-set` inside a detached background shell. Running `TESSERACT_SKIP_LOGIN_THEME=1 "$hook_dir/tesseract-theme" tesseract` immediately after `omarchy theme set tesseract` removes that race and guarantees live tmux panes are transparent as soon as `install.sh` exits.

### Failure modes and trade-offs

- All tmux operations are best-effort (`|| true`) so a missing tmux binary, no running server, or a pane closing mid-loop never breaks a theme switch.
- Desktop Go commands (`internal/desktop`) continue not to touch tmux directly, preserving `architecture_test.go` and the `desktop` spec boundary.
- OSC 111 resets only the pane's dynamic background color (OSC 11), leaving OSC 10 foreground (`#ffffff`), OSC 12 cursor (`#ffffff`), selection colors, and `mode-style "bg=#ffffff,fg=#000000"` untouched.
