# Tasks

- [x] 1.1 Update `install.sh` and `install_test.go` so `tesseract-restore.service` runs `After=graphical-session.target`
- [x] 1.2 Add `internal/tmux/wayland.go` and `internal/tmux/wayland_test.go` with `ResolveWaylandDisplay` and `SyncWaylandDisplay`
- [x] 1.3 Call `SyncWaylandDisplay` in `internal/snapshot/snapshot.go`, `internal/peer/start.go`, `internal/peer/root.go`, `internal/peer/restart.go`, and `internal/peer/fork.go`
- [x] 1.4 Run `openspec validate ensure-wayland-display-in-tmux-sessions --strict --no-interactive` and `GOWORK=off go test ./...`
