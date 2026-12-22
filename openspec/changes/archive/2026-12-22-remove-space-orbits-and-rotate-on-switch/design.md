# Design: remove-space-orbits-and-rotate-on-switch

- **Zero orbital rings:**
  - Remove the two tilted `orbitalRingSprite` rings from `SpaceBody.qml`.
  - Remove the equatorial `SpaceRing`, back/front window `SpaceRing` repeaters, and orbital `dust` speck repeater from `SpaceStage.qml` (leaving `SpaceRing.qml` untouched on disk so the 9-file manifest stays compatible).
- **Workspace-switch 4D rotation:**
  - `SpaceStage.qml` adds `property real cubeTurn: 0` with `Behavior on cubeTurn { id: cubeTurnEase; NumberAnimation { duration: 320; easing.type: Easing.OutCubic } }`.
  - `arrive()` snaps `cubeTurn` to `stage.columnSteps` with `cubeTurnEase.enabled = false` before re-enabling it.
  - `onColumnChanged` sets `stage.cubeTurn = stage.columnSteps`, so every move right (`+1`) or left (`-1`) animates `cubeTurn` cleanly by `±1.0` over `320ms` (fitting cleanly inside `hold-workspace-planets.sh`'s `350ms` tap-hold window).
  - `SpaceBody.qml` forwards `turn: body.turn` to `SpaceSphere.qml`.
  - `SpaceSphere.qml` adds `property real turn: 0`, triggers `updateGeometry()` on `onTurnChanged`, and couples all 4 rotation planes strongly to `turn`:
    - `aXW = 0.52 + t * 0.18 + turn * 1.5708 + bloom * 0.25` (a full 90° 4D eversion quarter-turn per workspace step!)
    - `aYZ = 0.64 + t * 0.11 + turn * 1.12`
    - `aZW = 0.30 + t * 0.08 + turn * 0.84`
    - `aXY = 0.16 + t * 0.05 + turn * 0.42`
