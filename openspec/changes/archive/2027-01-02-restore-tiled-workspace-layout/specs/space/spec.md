## ADDED Requirements

### Requirement: Tiled workspace layout snapshot and exact-position restore
`mf space snapshot [--pending]` MUST inspect live Hyprland normal workspaces (`id > 0`) and mapped non-ephemeral windows, reconstruct each workspace's exact dwindle binary space partition (BSP) tiling tree (split orientation, child order, and split ratios), record floating geometry, fullscreen state, active workspace/window, and per-window launch recipes (including `omarchy-tmux` session name, terminal child shell working directory, Google Chrome CDP tab URLs, Zathura document path, and generic `/proc` or `.desktop` app commands), and atomically write `~/.mf/state/workspace-layout.json`.

`mf space restore [--pending]` MUST replay the saved layout onto Hyprland by recreating each workspace's BSP tiling tree with `layoutmsg preselect`, verifying and correcting post-placement split orientation and order (`togglesplit`/`swapsplit`), applying saved split ratios (`splitratio exact`), restoring floating geometry and fullscreen states, and switching focus back to the saved active workspace and window. With `--pending`, restore MUST be a no-op unless `pending_restore` is `true` and MUST clear `pending_restore` atomically before launching applications.

#### Scenario: Complex nested dwindle layout is reconstructed and replayed in exact tiling positions
- **GIVEN** workspace 3 has three tiled windows in `[(A / B) | C]` layout (left column stacked `A` over `B` at 60% width, right column full-height `C` at 40% width)
- **WHEN** `mf space snapshot` runs and `mf space restore` replays the snapshot onto an empty Hyprland session
- **THEN** `A` and `C` MUST split horizontally first with `preselect r` and `splitratio exact 1.20`
- **AND** `B` MUST split `A` vertically with `preselect d` so `A` sits top-left, `B` bottom-left, and `C` full-height right

#### Scenario: Pending restore runs once and skips when already consumed
- **GIVEN** `~/.mf/state/workspace-layout.json` has `pending_restore: true`
- **WHEN** `mf space restore --pending` executes
- **THEN** `pending_restore` MUST be cleared atomically to `false` before apps launch
- **AND** a subsequent `mf space restore --pending` MUST exit 0 without launching duplicate windows
