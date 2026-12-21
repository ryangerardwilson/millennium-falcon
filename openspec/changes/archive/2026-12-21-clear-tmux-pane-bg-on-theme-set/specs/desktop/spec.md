## ADDED Requirements

### Requirement: The Tesseract theme hook keeps tmux pane backgrounds transparent

When `theme/hooks/tesseract-theme` runs for theme `tesseract` while a tmux server is running, it SHALL set global tmux `window-style` and `window-active-style` to `fg=#ffffff,bg=default`, SHALL write OSC 111 (`\033]111\007`) to every live tmux pane PTY under `/dev/pts/*` so each pane's dynamic background (`pane_bg`) returns to `default`, and SHALL refresh every attached tmux client so open terminal windows immediately render default-background cells transparently without restarting Alacritty or killing tmux sessions. When invoked for any theme other than `tesseract`, it MUST exit 0 without modifying tmux. `theme/alacritty.toml` SHALL keep `window.opacity = 0.0`, `transparent_background_colors = false`, `font.size = 7`, and `#ffffff`/`#000000` selection colors. After `install.sh` runs `omarchy theme set tesseract`, it SHALL run the installed `tesseract-theme` hook directly so non-interactive installs do not leave tmux panes opaque while Omarchy's detached hook queue runs.

#### Scenario: Hook clears omarchy-theme-set-tmux window style and per-pane OSC 11 background

- **GIVEN** a running tmux server whose global `window-style` and `window-active-style` are `fg=#ffffff,bg=#000000` and whose live pane PTY received OSC 11 `\033]11;#000000\007` so `pane_bg` is `#000000`
- **WHEN** `theme/hooks/tesseract-theme tesseract` runs
- **THEN** tmux global `window-style` and `window-active-style` MUST be `fg=#ffffff,bg=default`
- **AND** `pane_bg` on every live pane MUST be `default`
- **AND** tmux client output for empty cells MUST NOT emit an explicit `#000000` background escape (`\x1b[48;2;0;0;0m`)

#### Scenario: Hook ignores other themes

- **GIVEN** a running tmux server whose global `window-style` is `fg=#ffffff,bg=#000000` and whose pane `pane_bg` is `#000000`
- **WHEN** `theme/hooks/tesseract-theme tokyo-night` runs
- **THEN** it MUST exit 0 without changing `window-style` or `pane_bg`

#### Scenario: Installer runs the theme hook after activating the tesseract theme

- **GIVEN** `install.sh` installs the tesseract theme with theme activation enabled
- **WHEN** `omarchy theme set tesseract` finishes
- **THEN** `install.sh` MUST run `~/.config/omarchy/hooks/theme-set.d/tesseract-theme tesseract` with `TESSERACT_SKIP_LOGIN_THEME=1`
