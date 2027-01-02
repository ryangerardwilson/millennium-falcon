## Context

Hyprland runs with `general:layout = dwindle`, `dwindle:preserve_split = true`, and `dwindle:force_split = 2`. Every tiled workspace is a binary space partition (BSP) tree of window rectangles `(at[0], at[1], size[0], size[1])`. `mf-restore.service` already runs at `graphical-session.target` to restore tmux sessions via `mf restore sessions`.

## Goals / Non-Goals

- **Goals:**
  - Capture exact tiling positions, split orientations, child ordering, split ratios, floating window coordinates/sizes, fullscreen flags, and active workspace/window focus across all normal workspaces (`workspace.id > 0`).
  - Restore apps cleanly with their state: `omarchy-tmux` (exact tmux session), `omarchy-terminal` / terminals (child shell `cwd` + safe explicit `-e` or `mf cp` TUI), `google-chrome` (CDP non-blank tab URLs despite Omarchy's `--no-startup-window` prewarm), `org.pwmt.zathura` (exact file path), web apps, and generic `/proc` or `.desktop` apps.
  - Guarantee exact BSP tiling replay using `focuswindow` + `layoutmsg preselect r|d` + window mapping wait + post-placement geometry verification (`layoutmsg togglesplit` / `layoutmsg swapsplit`) + `splitratio exact <r>`.
  - Make automatic post-reboot restore strictly one-shot (`pending_restore: true` cleared atomically before launching windows) and idempotent.
- **Non-Goals:**
  - Restoring ephemeral overlays (`omarchy-launcher`, `org.omarchy.crusade`, `org.omarchy.musica`, `org.omarchy.nlp`, `org.omarchy.slack`, `com.ryan.rec`, `xdg-desktop-portal*`) or special scratchpad workspaces (`id <= 0`).
  - Re-executing arbitrary interactive shell commands that were mid-flight inside a plain shell terminal.

## Decisions

1. **Exact BSP Reconstruction (`BuildTileTree`):** Recursively partition tiled windows by finding a guillotine vertical cut (`split = "horizontal"`, Left | Right) or horizontal cut (`split = "vertical"`, Top / Bottom) within a gap tolerance, recording the normalized Hyprland `splitratio` `2 * firstSpan / totalSpan` clamped to `[0.2, 1.8]`.
2. **Preorder Anchor-Split Replay:** For any `Split(dir, ratio, Left, Right)`, place `Left`'s first leaf (`addrA`), focus `addrA`, arm `layoutmsg preselect r` (horizontal) or `d` (vertical), place `Right`'s first leaf (`addrB`) (or claim/move an already-mapped extra window for single-instance apps like Chrome), verify actual `(at, size)` geometry with `togglesplit`/`swapsplit` self-healing, apply `splitratio exact <ratio>` when `|ratio - 1.0| > 0.03`, and recurse into `Left` (anchored at `addrA`) and `Right` (anchored at `addrB`).
3. **One-Shot State File (`~/.mf/state/workspace-layout.json`):** Written atomically via temp-file + rename (`0600`), overrideable via `MF_SPACE_LAYOUT_FILE` or `MF_ROOT`. `mf space restore --pending` exits 0 immediately when the file is missing or `pending_restore` is false, and clears `pending_restore` atomically before launching apps so a crash or Hyprland reload never loops.
4. **Systemd Ordering:** `mf-space-restore.service` runs `After=graphical-session.target mf-restore.service` with `ConditionEnvironment=HYPRLAND_INSTANCE_SIGNATURE`, guaranteeing tmux sessions exist before `omarchy-tmux` windows attach.
