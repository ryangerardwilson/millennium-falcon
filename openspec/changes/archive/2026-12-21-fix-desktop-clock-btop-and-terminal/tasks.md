## Tasks

- [x] 1. Validate the OpenSpec change with `npm exec -- openspec validate fix-desktop-clock-btop-and-terminal --strict --no-interactive`.
- [x] 2. Update `desktop/omarchy/plugins/tesseract.clock/BarWidget.qml` so left-clicking does nothing while right-click cycles format and middle-click opens the timezone menu.
- [x] 3. Update `internal/desktop/rig.go` to strip any `click` setting from `tesseract.clock` during `snapshot rig` and `apply rig`, and reload Hyprland when `apply rig` changes `~/.config/hypr`.
- [x] 4. Add `internal/desktop/btop.go` and wire `applyBtop` into `internal/desktop/apply.go` so desktop apply ensures `color_theme = "current"` in `btop.conf` and the `current.theme` symlink while keeping all other btop settings intact.
- [x] 5. Update `theme/tmux.conf`, `tmux/tmux.conf.d/90-theme.conf`, and `theme/hooks/tesseract-theme` so tmux keeps `bg=default` for `window-style` and `window-active-style`.
- [x] 6. Update `~/.tesseract/rig/omarchy/shell.json` (remove clock `click`) and `~/.tesseract/rig/hypr/hyprland.lua` / `hyprland.conf` (terminal `opacity = "1.0 override 1.0 override"`).
- [x] 7. Add/update unit tests in `internal/desktop/rig_test.go` and `internal/desktop/btop_test.go` and run `GOWORK=off go test ./...`.
- [x] 8. Archive the OpenSpec change after tests pass.
- [x] 9. Apply the rig to the live desktop and verify live files, bar, btop, Hyprland, and Alacritty/tmux.
