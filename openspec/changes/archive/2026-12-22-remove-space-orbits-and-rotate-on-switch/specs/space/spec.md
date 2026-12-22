## MODIFIED Requirements

### Requirement: The space navigator renders workspaces as GPU 4D tesseract hypercubes instead of planets

`quickshell/space-navigator/` SHALL render each workspace in `SpaceBody.qml` and `SpaceSphere.qml` as a monochrome GPU-batched 4D rotating hypercube (16 vertices, 32 dual-pass luminous edges, 4D→3D→2D perspective projection, and no dark-glass planet sphere, solar-flare wisps, or orbital rings) with a centered plain-text workspace label. `SpaceStage.qml` SHALL NOT render planetary `SpaceRing` orbits or orbital dust bands, and SHALL drive directional 4D rotation (`cubeTurn` / `turn`) whenever the workspace selection moves so switching workspaces via `Super+Shift+H` or `Super+Shift+L` visibly rotates the 4D tesseract in the direction of movement. `SpaceSatellite.qml` SHALL render each window node as a luminous geometric diamond vertex (with a diamond frame when carried) rather than a round sphere. `SpaceStage.qml` SHALL preserve follow-mode snap animations, clear-void follow overlays, plain-text rendering for all `Text` items, and zero `QtQuick3D` or `Canvas` usage.

#### Scenario: Space navigator uses 4D hypercube geometry without planetary spheres

- **GIVEN** the embedded `quickshell/space-navigator` assets
- **WHEN** `SpaceSphere.qml`, `SpaceBody.qml`, `SpaceStage.qml`, and `SpaceSatellite.qml` are inspected
- **THEN** `SpaceSphere.qml` MUST project a 4D hypercube (`rotate4D`, `project4D`) coupled to workspace `turn` using GPU quads without `Canvas {` or `QtQuick3D`
- **AND** `SpaceBody.qml` MUST NOT render solar-flare `Wisp` filaments or orbital rings
- **AND** `SpaceStage.qml` MUST NOT instantiate `SpaceRing {`
- **AND** every `Text {` item MUST keep `textFormat: Text.PlainText`

#### Scenario: Follow-mode workspace switch animates 4D hypercubes over the live desktop

- **GIVEN** follow mode is active (`TESSERACT_SPACE_FOLLOW=1`)
- **WHEN** the active workspace changes via `Super+Shift+H` or `Super+Shift+L`
- **THEN** the black void MUST remain clear (`voidOpacity: 0`)
- **AND** the target workspace's 4D hypercube MUST snap quickly to center stage and rotate directionally through 4D on the workspace move
