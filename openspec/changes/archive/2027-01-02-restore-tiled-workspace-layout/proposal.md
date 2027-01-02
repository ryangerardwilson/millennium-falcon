## Why

`mf reboot` and `mf shutdown` currently checkpoint and restore tmux sessions across reboots, but desktop applications tiled across Hyprland workspaces (terminals, `omarchy-tmux` windows, Google Chrome, Zathura PDFs, web apps, and other desktop apps) are lost on reboot and have to be manually reopened, moved to their workspaces, and re-tiled into place.

## What Changes

- Add deterministic Hyprland workspace tiling layout snapshotting (`mf space snapshot [--pending]`) that captures every normal workspace's windows, reconstructs each workspace's exact dwindle binary space partition (BSP) split tree (split orientation, child order, and split ratios), captures floating/fullscreen geometry and active workspace focus, and resolves per-app launch recipes (including attached tmux session name, terminal child shell `cwd`, Chrome CDP tab URLs, Zathura document path, and `/proc`/`.desktop` app commands).
- Add deterministic workspace layout restoration (`mf space restore [--pending]`) that waits for Hyprland readiness, replays each workspace's exact BSP tiling tree using `layoutmsg preselect`, geometry self-healing (`togglesplit`/`swapsplit`), and `splitratio exact`, restores floating geometry and fullscreen flags, handles single-instance multi-window apps without duplication, and returns focus to the saved active workspace and window.
- Wire `mf reboot` and `mf shutdown` (`internal/reboot`) to save the workspace layout with `pending_restore: true` before powering down (failing closed when Hyprland is live and snapshot fails; no-op when running headless without `HYPRLAND_INSTANCE_SIGNATURE`).
- Install and enable `mf-space-restore.service` (`After=graphical-session.target mf-restore.service`) in `install.sh` so post-reboot login restores tmux sessions first and then automatically replays the pending tiled workspace layout once.

## Capabilities

### New Capabilities
- None (extends existing `space` and `tesseract` specifications).

### Modified Capabilities
- `space`: Add tiled workspace layout snapshot and exact BSP tiling position restoration (`mf space snapshot`, `mf space restore`).
- `tesseract`: Extend `mf reboot` and `mf shutdown` to snapshot live Hyprland workspace layouts before power actions and restore them automatically on next login via `mf-space-restore.service`.

## Impact

- `internal/space/`: new `layout.go`, `capture.go`, `restore.go`, and `layout_test.go`.
- `internal/reboot/`: snapshot Hyprland workspace layout in `Local(api)` and report saved workspaces/windows.
- `internal/cli/`: expose `mf space snapshot [--pending]` and `mf space restore [--pending]` in dispatch and help.
- `architecture_test.go`: allow `internal/reboot` to import `internal/space`.
- `install.sh` & `install_test.go`: install and enable `mf-space-restore.service`.
