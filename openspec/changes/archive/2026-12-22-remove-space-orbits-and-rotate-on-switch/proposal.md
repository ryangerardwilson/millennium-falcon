# Proposal: remove-space-orbits-and-rotate-on-switch

## Why

The workspace switch overlay (`quickshell/space-navigator`, shown on `Super+Shift+H/L`) still draws planetary orbital rings (`SpaceRing` equatorial track, concentric window shells, orbital dust specks, and the tilted hairline rings around `SpaceBody`), which clutter the pure 4D hypercube aesthetic. In addition, the 4D tesseract currently rotates only on a slow time clock instead of visibly rotating in response to moving between workspaces.

## What Changes

- Remove all orbital rings and orbital dust from the workspace overlay:
  - Remove the two tilted `orbitalRingSprite` rings from `quickshell/space-navigator/SpaceBody.qml`.
  - Remove the equatorial `SpaceRing`, concentric window `SpaceRing` shells, and orbital `dust` speck repeater from `quickshell/space-navigator/SpaceStage.qml`.
- Drive bold directional 4D tesseract rotation from workspace moves:
  - Add an eased `cubeTurn` property in `SpaceStage.qml` tracking `columnSteps` (snapped on `arrive()` and animated over `320ms OutCubic` on every workspace switch) and pass `turn: stage.cubeTurn` into `SpaceBody` → `SpaceSphere`.
  - In `SpaceSphere.qml`, couple the 4D rotation planes (`XW`, `YZ`, `ZW`, `XY`) directly to `turn` so switching right (`Super+Shift+L`) crisply rotates the hypercube forward through 4D (`+π/2` in `XW`, plus coupled `YZ`/`ZW`/`XY` turns) and switching left (`Super+Shift+H`) rotates it cleanly in the opposite direction.
- Update `internal/assets/assets_test.go` to verify `SpaceStage.qml` renders no `SpaceRing` orbits, `SpaceBody.qml` renders no `orbitalRingSprite`, and `SpaceSphere.qml` couples 4D rotation to `turn`.

## Non-goals

- Removing `SpaceRing.qml` from the embedded 9-file asset manifest.
- Changing follow-mode timing, Hyprland keybindings, or `SpaceNavigator.qml` IPC/keys.

## Affected Capabilities

- `space`
