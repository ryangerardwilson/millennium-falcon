# space Specification

## Purpose
TBD - created by archiving change follow-space-while-held. Update Purpose after archive.
## Requirements
### Requirement: The Super+T menu does not open the space navigator

In the Super+T tmux view, Tab SHALL walk the tmux sessions, Musica, and the Slack desk, and SHALL NOT show the space navigator. The next Super+T SHALL open on the tmux sessions. `tesseract open space` SHALL still open the interactive navigator.

#### Scenario: Tab skips the space
- **GIVEN** the Super+T tmux view is showing the sessions
- **WHEN** the operator presses Tab
- **THEN** Musica MUST show
- **AND** the space navigator MUST NOT show

### Requirement: The navigator can follow the active workspace

When the host sets follow mode, the navigator SHALL open on the workspace named by the host, or on the active workspace when none is named. It SHALL then read the space again and, when the active workspace changes, SHALL move the selection to that workspace so the stage animates the move. Follow mode MUST NOT take the keyboard. A later list MUST NOT reset the selection to the opening place.

#### Scenario: The selection moves to the new active workspace
- **GIVEN** follow mode is on and the navigator is showing workspace 2
- **WHEN** the active workspace becomes 3
- **THEN** the selection MUST move to workspace 3

### Requirement: Follow mode leaves the workspace visible

When the host sets follow mode, the navigator SHALL clear the black void so the desktop behind the overlay stays visible. `tesseract open space` SHALL keep the black void.

#### Scenario: Follow mode shows the planets over the workspace
- **GIVEN** follow mode is on
- **WHEN** the navigator draws the planet picture
- **THEN** the black void MUST be clear
- **AND** the workspace behind the overlay MUST stay visible

#### Scenario: The interactive overlay keeps the black void
- **GIVEN** `tesseract open space` is open
- **WHEN** the navigator draws the planet picture
- **THEN** the black void MUST stay

### Requirement: Follow mode opens and turns quickly

When the host sets follow mode, the navigator SHALL open with a short snap and SHALL turn the orbit quickly when the active workspace changes. `tesseract open space` SHALL keep the longer interactive opening.

#### Scenario: Follow mode snaps onto the workspace
- **GIVEN** follow mode is on
- **WHEN** the navigator opens
- **THEN** the planet picture MUST settle with a short snap

#### Scenario: A follow workspace change turns quickly
- **GIVEN** follow mode is on and the navigator is showing workspace 2
- **WHEN** the active workspace becomes 3
- **THEN** the orbit MUST turn quickly to workspace 3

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

