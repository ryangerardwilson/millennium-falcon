## ADDED Requirements

### Requirement: The space navigator renders workspaces as GPU 4D tesseract hypercubes instead of planets

`quickshell/space-navigator/` SHALL render each workspace in `SpaceBody.qml` and `SpaceSphere.qml` as a monochrome GPU-batched 4D rotating hypercube (16 vertices, 32 dual-pass luminous edges, 4D→3D→2D perspective projection, and no dark-glass planet sphere or solar-flare wisps) accompanied by delicate gyroscopic orbital hairlines on the selected workspace and a centered plain-text workspace label. `SpaceSatellite.qml` SHALL render each window node as a luminous geometric diamond vertex (with a diamond frame when carried) rather than a round sphere. `SpaceStage.qml` SHALL drive continuous hypercube rotation from a single shared `FrameAnimation` phase while preserving follow-mode snap animations, clear-void follow overlays, plain-text rendering for all `Text` items, and zero `QtQuick3D` or `Canvas` usage.

#### Scenario: Space navigator uses 4D hypercube geometry without planetary spheres

- **GIVEN** the embedded `quickshell/space-navigator` assets
- **WHEN** `SpaceSphere.qml`, `SpaceBody.qml`, and `SpaceSatellite.qml` are inspected
- **THEN** `SpaceSphere.qml` MUST project a 4D hypercube (`rotate4D`, `project4D`) using GPU quads without `Canvas {` or `QtQuick3D`
- **AND** `SpaceBody.qml` MUST NOT render solar-flare `Wisp` filaments
- **AND** every `Text {` item MUST keep `textFormat: Text.PlainText`

#### Scenario: Follow-mode workspace switch animates 4D hypercubes over the live desktop

- **GIVEN** follow mode is active (`TESSERACT_SPACE_FOLLOW=1`)
- **WHEN** the active workspace changes via `Super+Shift+H` or `Super+Shift+L`
- **THEN** the black void MUST remain clear (`voidOpacity: 0`)
- **AND** the target workspace's 4D hypercube MUST snap quickly to center stage and flare in 4D perspective
