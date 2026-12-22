## ADDED Requirements

### Requirement: Tesseract keeps a live WAYLAND_DISPLAY in tmux sessions and restored panes

`install.sh` SHALL configure `~/.config/systemd/user/tesseract-restore.service` with `After=graphical-session.target` so session restore starts after the graphical session environment (including `PATH` and `WAYLAND_DISPLAY`) is imported.

When restoring sessions, starting a managed session, ensuring `super`, restarting agent panes, or forking a pane, tesseract SHALL resolve a live Wayland socket (`WAYLAND_DISPLAY` when accepting connections, or the first live `$XDG_RUNTIME_DIR/wayland-*` Unix socket skipping `*.lock`), SHALL update `api.Env["WAYLAND_DISPLAY"]`, and SHALL update tmux's global `WAYLAND_DISPLAY` environment so tmux sessions, respawned panes, copy-mode `wl-copy`, and launched `k2so` brokers inherit the live Wayland display.

#### Scenario: Restore service orders after graphical-session.target
- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <binary>`
- **THEN** `~/.config/systemd/user/tesseract-restore.service` MUST set `After=graphical-session.target`

#### Scenario: SyncWaylandDisplay repairs unset or stale WAYLAND_DISPLAY on tmux
- **GIVEN** `api.Env` has `WAYLAND_DISPLAY` unset or pointing to a dead `wayland-0`
- **AND** `$XDG_RUNTIME_DIR` contains a live Unix socket `wayland-1` alongside `wayland-1.lock`
- **WHEN** `api.SyncWaylandDisplay()` runs
- **THEN** `api.Env["WAYLAND_DISPLAY"]` SHALL be set to `wayland-1`
- **AND** tmux's global `WAYLAND_DISPLAY` environment SHALL be set to `wayland-1`
