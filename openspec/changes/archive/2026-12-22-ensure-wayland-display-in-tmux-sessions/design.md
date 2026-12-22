# Design: Live WAYLAND_DISPLAY propagation in tesseract

## Systemd ordering

- `tesseract-restore.service` switches from `After=graphical-session-pre.target` to `After=graphical-session.target`, while keeping `WantedBy=graphical-session.target` and `Restart=on-failure` (identical to `tesseract-display.service`). This ensures `WAYLAND_DISPLAY` and `PATH` are already in the systemd user environment before `tesseract restore sessions` launches the tmux server.

## Runtime socket resolution and tmux sync

- `internal/tmux/wayland.go` inspects `api.Env["WAYLAND_DISPLAY"]` and `api.Env["XDG_RUNTIME_DIR"]`.
- If `WAYLAND_DISPLAY` is already set and its Unix socket accepts a connection, it is kept.
- Otherwise, `XDG_RUNTIME_DIR/wayland-*` (sorted, skipping `*.lock`) is checked for a live Unix socket.
- `api.SyncWaylandDisplay()` updates `api.Env["WAYLAND_DISPLAY"]` with the resolved live socket and runs `tmux set-environment -g WAYLAND_DISPLAY <val>` (best-effort when the tmux server is not running yet, since `api.Env` will be inherited when the first session starts the server).
- `RestoreSnapshot` syncs before and after restoring sessions; `StartSession` and `RestartSessions` sync and pass `-e WAYLAND_DISPLAY=<val>` on `respawn-pane` (unless the caller explicitly passed `WAYLAND_DISPLAY` via `--env`); `EnsureSuper` and `Fork`/`forkAgent` sync before creating/execing.
