## 1. Layout Model, BSP Reconstruction & Persistence

- [x] 1.1 Implement `internal/space/layout.go` (`LayoutSnapshot`, `WorkspaceLayout`, `TileNode`, `WindowSpec`, `WindowKind`, `BuildTileTree`, atomic JSON save/load/clear-pending)
- [x] 1.2 Implement `internal/space/capture.go` (`Inspector` port, `/proc` cmdline/cwd/child inspection, tmux session extraction, Chrome CDP tab URL capture, ephemeral overlay filtering, `SnapshotLayout`)
- [x] 1.3 Implement `internal/space/restore.go` (Hyprland readiness wait, preorder BSP replay with `preselect`, `movetoworkspace` rescue, `togglesplit`/`swapsplit` geometry self-healing, `splitratio exact`, floating/fullscreen restore, and active workspace/window focus restoration)

## 2. Reboot, CLI & Systemd Wiring

- [x] 2.1 Wire `mf space snapshot [--pending]` and `mf space restore [--pending]` into `internal/cli/cli.go`, `internal/cli/help.go`, and `internal/space/space.go` `Usage`
- [x] 2.2 Wire workspace layout snapshot (`pending_restore: true`) into `internal/reboot/reboot.go` (`Local`) and allow `internal/reboot` -> `internal/space` in `architecture_test.go`
- [x] 2.3 Install and enable `mf-space-restore.service` in `install.sh` (ordered after `mf-restore.service`)

## 3. Verification

- [x] 3.1 Add comprehensive unit tests in `internal/space/layout_test.go`, `internal/reboot/reboot_test.go`, and `install_test.go`
- [x] 3.2 Run `GOWORK=off go test ./...`, `GOWORK=off go vet ./...`, `mf r2d2 ast gap`, and `openspec validate --all --strict --no-interactive`
- [x] 3.3 Archive change, bump version, commit, push, and install `mf`
