# Proposal: Ensure live WAYLAND_DISPLAY in tesseract-managed tmux sessions

## Why

`tesseract-restore.service` currently starts `After=graphical-session-pre.target`, which races ahead of `uwsm` importing `WAYLAND_DISPLAY` and `HYPRLAND_INSTANCE_SIGNATURE` into systemd's user environment. Furthermore, if `tesseract` restores, starts, ensures `super`, restarts, or forks a pane when `WAYLAND_DISPLAY` is unset or stale (for example after a compositor restart), the tmux server, its panes, tmux copy-mode (`wl-copy`), and `k2so` brokers launched in those panes inherit a missing or stale `WAYLAND_DISPLAY`.

## What Changes

- Order `tesseract-restore.service` `After=graphical-session.target` in `install.sh` (matching `tesseract-display.service`) so session restore runs after the Wayland compositor and UWSM environment import are ready.
- Add live Wayland socket discovery and tmux environment sync (`ResolveWaylandDisplay` and `SyncWaylandDisplay`) in `internal/tmux/wayland.go`.
- Sync `WAYLAND_DISPLAY` in `RestoreSnapshot`, `StartSession`, `EnsureSuper`, `RestartSessions`, and `Fork`/`forkAgent` so tmux sessions, respawned panes, and `k2so` processes inherit the live Wayland display.

## Non-goals

- Exposing Wayland sockets inside `k2so` sandboxes (clipboard brokering is handled by `c3po` and `k2so`).
