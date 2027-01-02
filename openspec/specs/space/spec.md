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

### Requirement: The X axis is the normal workspaces in id order

tesseract SHALL read workspaces with `hyprctl workspaces -j` and SHALL place on the X axis exactly the workspaces whose `id` is a positive integer, in ascending `id` order, as one row: a lower id is to the left of a higher id. A `special:` workspace, or any workspace whose `id` is below 1, MUST NOT be on the axis. tesseract MUST NOT add a workspace that `hyprctl workspaces -j` does not report, and MUST NOT arrange workspaces in a grid or a second row. A reported workspace with no windows SHALL stay on the axis with no apps.

#### Scenario: Workspaces sit left to right by id

- **GIVEN** `hyprctl workspaces -j` reports workspace ids 3, -98 (`special:musica-hidden`), 1, and 2, in that order
- **WHEN** tesseract builds the space
- **THEN** the X axis MUST be workspaces 1, 2, 3, left to right
- **AND** the special workspace MUST NOT be on it

#### Scenario: An empty workspace keeps its place

- **GIVEN** `hyprctl workspaces -j` reports workspaces 1 and 4, and no window is on workspace 4
- **WHEN** tesseract builds the space
- **THEN** workspace 4 MUST be on the X axis after workspace 1 with no apps

#### Scenario: A workspace Hyprland does not report is not invented

- **GIVEN** a window reports `workspace.id` 7 and `hyprctl workspaces -j` does not report workspace 7
- **WHEN** tesseract builds the space
- **THEN** there MUST be no workspace 7 on the X axis
- **AND** that window MUST NOT be an app

### Requirement: The Z axis orders one workspace's windows by focusHistoryID

tesseract SHALL read windows with `hyprctl clients -j`. A window SHALL be an app of exactly one workspace, the one its `workspace.id` names; a pinned window MUST NOT be copied onto any other workspace. A window whose `mapped` is false or whose `hidden` is true MUST NOT be an app. The apps of one workspace SHALL be ordered by the `focusHistoryID` field, ascending, compared only among the windows of that workspace: the window with the lowest value is the front app, and each higher value sits one app deeper. `focusHistoryID` counts recency across the whole desktop, so at most one workspace, the one holding the most recently focused window, has a front app whose value is 0. A window with a negative `focusHistoryID` SHALL sit behind every window with a non-negative one, and windows with equal values SHALL keep their `hyprctl clients -j` order. A window's position or size (`at`, `size`) MUST NOT affect the order.

#### Scenario: The most recently focused window of a workspace is the front app

- **GIVEN** workspace 3 holds a terminal with `focusHistoryID` 0 at `at` [640, 26] and a PDF viewer with `focusHistoryID` 2 at `at` [0, 26]
- **WHEN** tesseract builds the space
- **THEN** the terminal MUST be the front app of workspace 3 and the PDF viewer the app behind it

#### Scenario: A background workspace's front app is relative

- **GIVEN** the window with `focusHistoryID` 0 is on workspace 3, and workspace 1 holds windows with `focusHistoryID` 5 and 3
- **WHEN** tesseract builds the space
- **THEN** the window with `focusHistoryID` 3 MUST be the front app of workspace 1 and the window with 5 the app behind it

#### Scenario: Hidden and unmapped windows are not apps

- **GIVEN** workspace 1 holds a window with `hidden` true, a window with `mapped` false, and a window with both `mapped` true and `hidden` false
- **WHEN** tesseract builds the space
- **THEN** workspace 1 MUST have exactly one app, the mapped window that is not hidden

#### Scenario: A pinned window stays on its own workspace

- **GIVEN** a pinned window reports `workspace.id` 2 and workspaces 1, 2, and 3 exist
- **WHEN** tesseract builds the space
- **THEN** that window MUST be an app of workspace 2 only

### Requirement: tesseract space list prints the space as JSON

`tesseract space list` SHALL print one JSON object. Its `workspaces` array SHALL be the X axis in order; each workspace SHALL carry `id`, `name`, and `layers`, and `layers` SHALL be its Z axis front first, each app carrying `address`, `class`, and `title`. The object SHALL carry `active`, the `id` that `hyprctl activeworkspace -j` reports, when that workspace is on the X axis, and SHALL omit it otherwise. Listing MUST only read Hyprland state: it MUST NOT run `hyprctl dispatch` or `hyprctl keyword`, and it MUST NOT start, restore, or attach a tmux session.

#### Scenario: Listing reads and prints

- **GIVEN** Hyprland reports workspaces 1, 2, and 3, the active workspace 3, and workspace 3 holds a terminal with `focusHistoryID` 0 and a PDF viewer with `focusHistoryID` 2
- **WHEN** the operator runs `tesseract space list`
- **THEN** it MUST print workspaces 1, 2, and 3 in that order with `active` 3, and workspace 3's `layers` MUST be the terminal and then the PDF viewer
- **AND** hyprctl MUST NOT receive `dispatch` or `keyword`

### Requirement: tesseract space focus focuses one app

`tesseract space focus <workspace-id> <address>` SHALL accept only a positive integer `<workspace-id>` and an `<address>` of `0x` followed by hexadecimal digits. It SHALL confirm from a fresh `hyprctl clients -j` that `<address>` is an app of workspace `<workspace-id>`. It SHALL then run `hyprctl dispatch 'hl.dsp.focus({ workspace = "<workspace-id>" })'` followed by `hyprctl dispatch 'hl.dsp.focus({ window = "address:<address>" })'`, and no other dispatch. A malformed argument, or an address that is not an app of that workspace, MUST exit non-zero before any dispatch. A dispatch that exits non-zero or replies with anything other than `ok` MUST make the command exit non-zero, and a failed workspace dispatch MUST stop the window dispatch. `tesseract space focus` MUST NOT run `hyprctl dispatch focuswindow`, `movetoworkspacesilent`, or `hyprctl keyword`, and MUST NOT move any window to another workspace.

#### Scenario: Focusing an app

- **GIVEN** window `0x3a` is a mapped, not hidden window on workspace 3
- **WHEN** the operator runs `tesseract space focus 3 0x3a`
- **THEN** hyprctl MUST receive `dispatch 'hl.dsp.focus({ workspace = "3" })'` and then `dispatch 'hl.dsp.focus({ window = "address:0x3a" })'`
- **AND** it MUST receive no other dispatch

#### Scenario: A stale app is refused

- **GIVEN** window `0x3a` is now on workspace 2, or no longer exists
- **WHEN** the operator runs `tesseract space focus 3 0x3a`
- **THEN** the command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: A malformed target is refused

- **GIVEN** any desktop
- **WHEN** the operator runs `tesseract space focus 0 0x3a`, `tesseract space focus 3 special`, or `tesseract space focus 3 '0x3a" })'`
- **THEN** each command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: Hyprland refuses the window

- **GIVEN** window `0x3a` is an app of workspace 3 and Hyprland replies `hl.focus: window not found` to the window dispatch
- **WHEN** the operator runs `tesseract space focus 3 0x3a`
- **THEN** the command MUST exit non-zero and report that reply

### Requirement: tesseract space move moves one window to a workspace

`tesseract space move <workspace-id> <address>` SHALL accept only a positive integer `<workspace-id>` and an `<address>` of `0x` followed by hexadecimal digits. It SHALL confirm from a fresh `hyprctl clients -j` that `<address>` is an app of a workspace. When that app is on another workspace, it SHALL run exactly one dispatch, `hyprctl dispatch 'hl.dsp.window.move({ workspace = "<workspace-id>", window = "address:<address>" })'`: the stock Hyprland bind `hl.dsp.window.move({ workspace = i })` with the window selector that `tesseract space focus` uses. When the app is already on that workspace, it SHALL dispatch nothing. A malformed argument, or an address that is not an app, MUST exit non-zero before any dispatch. A dispatch that exits non-zero or replies with anything other than `ok` MUST make the command exit non-zero. tesseract MUST NOT run `movetoworkspacesilent` or `hyprctl keyword`, and MUST NOT send a z-order dispatch, such as `hl.dsp.window.alter_zorder` or `hl.dsp.window.bring_to_top`, whose arguments are not documented under `/usr/share/hypr`.

#### Scenario: Moving a window

- **GIVEN** window `0x3b` is a mapped, not hidden window on workspace 3
- **WHEN** the operator runs `tesseract space move 1 0x3b`
- **THEN** hyprctl MUST receive `dispatch 'hl.dsp.window.move({ workspace = "1", window = "address:0x3b" })'`
- **AND** it MUST receive no other dispatch

#### Scenario: A window already on the workspace stays

- **GIVEN** window `0x3b` is an app of workspace 3
- **WHEN** the operator runs `tesseract space move 3 0x3b`
- **THEN** the command MUST exit zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: A missing window is refused

- **GIVEN** no window with address `0x99` is an app of any workspace
- **WHEN** the operator runs `tesseract space move 1 0x99`
- **THEN** the command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: A malformed move is refused

- **GIVEN** any desktop
- **WHEN** the operator runs `tesseract space move 0 0x3a`, `tesseract space move 3 special`, or `tesseract space move 3 '0x3a" })'`
- **THEN** each command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

### Requirement: tesseract open space opens the graphical navigator

`tesseract open space` SHALL open a Quickshell overlay that draws the X axis and the selected workspace's apps as the orbital system that "The graphical navigator draws the space as an orbital system" requires, each app showing its class and title, and that moves as "The graphical navigator moves like an orbiting system" requires. The overlay SHALL start on the active workspace's front app, or on the first workspace when the active one is not on the X axis. Left or `h` SHALL select the workspace to the left and Right or `l` the workspace to the right, at that workspace's front app. Up or `k` SHALL select the next app toward the front, one shell inward, and Down or `j` the next app deeper, one shell outward. Both axes SHALL cycle: Left or `h` on the first workspace SHALL select the last workspace and Right or `l` on the last SHALL select the first, at that workspace's front app, and Up or `k` on the front app SHALL select the deepest app and Down or `j` on the deepest app SHALL select the front app. With one workspace, or one app, a move on that axis SHALL keep the current selection, and a workspace with no apps has no app to move to. Enter or Ctrl+M SHALL carry the selected app's satellite out of its shell toward the eye, then close the overlay and focus the selected workspace and app; with no app selected, Enter or Ctrl+M SHALL do nothing. `s` SHALL carry the selected app as "The graphical navigator carries a window in shift mode" requires. With no window carried, `q`, Escape, or a click SHALL close the overlay without focusing anything. The overlay SHALL get its data from `tesseract space list`, SHALL focus through `tesseract space focus`, SHALL move a window through `tesseract space move`, SHALL add a workspace through `tesseract space new`, and SHALL close one through `tesseract space close`; it MUST NOT run or parse `hyprctl` itself. Opening the navigator, moving inside it, carrying a window, cancelling a carry, and dismissing it MUST NOT change the focused window, the focused workspace, or any window's workspace; Enter, Ctrl+M, the second `s` of shift mode, `n`, and `dd` SHALL be the only changes, `n` and `dd` as "The navigators add a workspace with n and close one with dd" requires.

#### Scenario: Moving chooses without focusing

- **GIVEN** the overlay is open on workspace 3's front app, and workspace 2 has two apps
- **WHEN** the operator presses `h` and then `j`
- **THEN** workspace 2's second app MUST be selected
- **AND** the overlay MUST NOT have run `tesseract space focus` or any `hyprctl dispatch`

#### Scenario: Moves cycle past either end

- **GIVEN** the overlay shows workspaces 1, 2, and 3, and workspace 2 has three apps
- **WHEN** the operator presses `h` on workspace 1, or `l` on workspace 3
- **THEN** `h` MUST select workspace 3 and `l` MUST select workspace 1, each at its front app
- **AND** on workspace 2, `k` on the front app MUST select the third app, and `j` on the third app MUST select the front app

#### Scenario: One workspace or one app stays put

- **GIVEN** the overlay shows one workspace with one app
- **WHEN** the operator presses `h`, `l`, `k`, or `j`
- **THEN** the same workspace and app MUST stay selected

#### Scenario: Enter focuses the chosen app

- **GIVEN** the overlay has workspace 2's app with address `0x2b` selected
- **WHEN** the operator presses Enter or Ctrl+M
- **THEN** the satellite of `0x2b` MUST rush out of its shell toward the eye
- **AND** only after that MUST the overlay close and run `tesseract space focus 2 0x2b`

#### Scenario: Dismissing leaves the desktop as it was

- **GIVEN** the overlay is open and the operator has moved the selection
- **WHEN** the operator presses `q` or Escape
- **THEN** the overlay MUST close without running `tesseract space focus`

### Requirement: The graphical navigator carries a window in shift mode

`s` SHALL pick up the selected app, the lit electron, and start shift mode; with no app selected, `s` SHALL do nothing. Until a second `s`, Hyprland MUST NOT change. While a window is carried, Left or `h` SHALL carry it to the workspace to the left and Right or `l` to the workspace to the right, each cycling past either end as a move on X does, and the orbit SHALL follow as it does for a move on X: the destination workspace SHALL become the nucleus, with the carried window's electron lit on its tight shell, as its front app, and off the workspace it left. Down or `j` SHALL carry the window one shell deeper in the destination workspace and Up or `k` one shell toward the front, each cycling between the front place and the deepest; the other apps SHALL keep their order, and the carried window SHALL take the place it was carried to. Each carry SHALL ease the picture one step, including a carry that cycles past an end, as a move does. The carried electron SHALL stay on the tight shell and be brighter than a selected electron, and the footer SHALL say `SHIFT` until the carry ends. Enter or Ctrl+M SHALL do nothing while a window is carried. Ctrl+M SHALL NOT pick up or put down a window. Escape or `q` SHALL cancel the carry: the picture SHALL return to where it stood before the first `s`, and nothing SHALL be dispatched. A second `s` SHALL put the window down. Put down where it was picked up, nothing SHALL change. Put down in a new place, the overlay SHALL hide, run `tesseract space move <workspace-id> <address>` for the destination workspace, and quit. Hyprland documents no arguments for a z-order dispatcher under `/usr/share/hypr`, so when the window was put down behind another window, or in a new place on its own workspace, the overlay SHALL run `tesseract space focus <workspace-id> <address>` after the move, and the window SHALL land on top of that workspace.

#### Scenario: The first s only picks up

- **GIVEN** the overlay rests on workspace 3's front app, a terminal
- **WHEN** the operator presses `s`
- **THEN** the terminal's electron MUST stay on the tight shell and grow brighter, and the footer MUST say `SHIFT`
- **AND** the overlay MUST NOT have run `tesseract space move`, `tesseract space focus`, or any `hyprctl dispatch`

#### Scenario: Carrying past the first workspace

- **GIVEN** workspaces 1, 2, 3, and 4, and the overlay carries window `0x1a`, picked up from workspace 1's front app
- **WHEN** the operator presses `h`
- **THEN** the orbit MUST turn one step back, and workspace 4 MUST become the nucleus with the electron of `0x1a` lit on its tight shell
- **AND** workspace 1 MUST no longer show `0x1a`
- **AND** nothing MUST be dispatched

#### Scenario: Carrying deeper keeps the other apps in order

- **GIVEN** the overlay carries a window to the front of a workspace whose apps are a terminal and then a PDF viewer
- **WHEN** the operator presses `j`, and then `j` again
- **THEN** the carried window MUST stand behind the terminal, and then behind the PDF viewer, while the terminal stays in front of the PDF viewer
- **AND** each step MUST ease the picture one step with the carried electron on the tight shell
- **AND** a third `j` MUST carry the window to the front again in one step

#### Scenario: The second s moves the window

- **GIVEN** the overlay carries window `0x1a` to the front of workspace 4
- **WHEN** the operator presses `s`
- **THEN** the overlay MUST hide and run `tesseract space move 4 0x1a`, and then close
- **AND** it MUST NOT run `tesseract space focus`

#### Scenario: Put down behind another window

- **GIVEN** the overlay carries window `0x3a` to workspace 2 and one shell deeper than workspace 2's front app
- **WHEN** the operator presses `s`
- **THEN** the overlay MUST hide and run `tesseract space move 2 0x3a` and then `tesseract space focus 2 0x3a`, and then close

#### Scenario: Escape cancels the carry

- **GIVEN** the overlay was on workspace 3's second app when `s` picked it up, and the window has since been carried to workspace 2
- **WHEN** the operator presses Escape
- **THEN** the picture MUST return to workspace 3's second app with every window in its old place, and the footer MUST stop saying `SHIFT`
- **AND** nothing MUST be dispatched
- **AND** a second Escape MUST close the overlay without focusing anything

#### Scenario: Enter while carrying does nothing

- **GIVEN** the overlay carries a window
- **WHEN** the operator presses Enter or Ctrl+M
- **THEN** the window MUST stay carried and nothing MUST be dispatched

#### Scenario: s without an app does nothing

- **GIVEN** the overlay rests on a workspace with no apps
- **WHEN** the operator presses `s`
- **THEN** no window MUST be carried and the footer MUST NOT say `SHIFT`

### Requirement: The graphical navigator draws the space as an orbital system

The overlay SHALL draw a black void with the selected workspace as the nucleus at its centre: a glowing glass sphere with the workspace's name on it and a faint spherical halo behind it. Every other X-axis workspace SHALL be a smaller glass sphere with its name on it, on one equatorial orbit around the nucleus, and that orbit SHALL be the X axis: one thin ring in perspective, seen from just above its plane so that it reads as left and right rather than as a flat diagram. The workspaces SHALL sit on the orbit by id, each one fixed step further round from the front than its neighbour, lower ids to the left of the nucleus and higher ids to the right, smaller and dimmer as the orbit turns them away. No workspace SHALL turn past the back of the orbit, so a lower id is never drawn round to the right of a higher one. The selected workspace's apps SHALL be electrons on concentric shells around the nucleus, in the orbit's plane: each shell a thin ellipse with one small satellite that carries its app's class and title. The selected app's shell SHALL be the tight, bright shell closest to the nucleus, and each deeper app's shell SHALL be wider and dimmer than the one inside it; at most four shells SHALL show beyond the selected one. The shells of apps in front of the selection SHALL sink onto the nucleus as faint traces whose satellites do not show. The half of a shell behind the nucleus SHALL pass behind it and the half in front SHALL pass in front of it. The overlay SHALL draw its spheres and rings with Qt Quick items and shapes through one perspective projection and MUST NOT import Qt Quick 3D. It MUST NOT draw a second orbit, a polar or tilted ring of workspaces, a column, a grid, or a floor rail, and MUST NOT place a window by its pixel position. It SHALL use white glass on a near-black void. The core MAY be a warm near-white and the rims, corona, orbit, and dust a cool near-white, and it MUST NOT add a second saturated colour. It SHALL show every workspace name, class, and title as plain text.

#### Scenario: The system at rest

- **GIVEN** workspaces 1, 2, 3, and 4, workspace 3 active, and workspace 3 holding a terminal as its front app and a PDF viewer behind it
- **WHEN** the overlay has finished opening and no key is pressed
- **THEN** workspace 3 MUST be the nucleus at the centre with `3` on it, workspaces 1 and 2 MUST sit on the orbit to its left, and workspace 4 to its right, each smaller and dimmer than the nucleus
- **AND** the terminal's shell MUST be the tight, bright shell around the nucleus with a satellite showing the terminal's class and title, and the PDF viewer's shell MUST be wider and dimmer, with a satellite showing its own class and title

#### Scenario: A deep workspace keeps its depth

- **GIVEN** the selected workspace has twelve apps and its front app is selected
- **WHEN** the overlay is at rest
- **THEN** the selected shell and at most four shells beyond it MUST show, each wider and dimmer than the one inside it

#### Scenario: The orbit keeps id order

- **GIVEN** workspaces 1 through 10 and workspace 1 selected
- **WHEN** the overlay is at rest
- **THEN** workspaces 2 through 10 MUST sit in id order round the right of the orbit, from the front toward the back
- **AND** none of them MUST be drawn round to the left of the nucleus

#### Scenario: A title is plain text

- **GIVEN** a window whose title is `<b>bold</b>`
- **WHEN** its satellite is drawn
- **THEN** the satellite MUST show the literal text `<b>bold</b>`

#### Scenario: No Qt Quick 3D

- **GIVEN** the overlay files that tesseract installs
- **WHEN** they are read
- **THEN** none of them MUST use `QtQuick3D`

### Requirement: The graphical navigator moves like an orbiting system

Opening the overlay SHALL settle the system out of a slow spin onto the starting workspace while the camera falls in toward the nucleus, and SHALL then unfurl the nucleus's shells out of it; the overlay MUST NOT fade in a still layout. A move on X SHALL turn the whole system about its vertical axis with a smooth ease of about 400 ms, never a slide along a line: the newly selected workspace swings round to the front and grows into the nucleus, the workspace left behind shrinks back onto its place on the orbit, every other workspace moves along the orbit, and the old nucleus's shells fold into it before the new nucleus's shells unfurl. A move on Z SHALL ease every shell's radius for about 380 ms: Down or `j` steps the selection outward to the next shell, which eases inward until it is the tight, bright shell while the shell that was selected sinks onto the nucleus, and Up or `k` steps the selection back inward, raising the shell in front of it out of the nucleus. A move that cycles past an end SHALL move the picture one step in the direction of its key, as any other move does: from the last workspace the orbit SHALL turn one step forward onto the first, from the first one step back onto the last, and a cycle between the front app and the deepest SHALL ease the shells one step; such a move MUST NOT turn the orbit the long way round or ease through every shell. Only the selection cycles: the workspaces at rest keep their places on the orbit, lower ids to the left and higher ids to the right. Enter or Ctrl+M SHALL carry the selected satellite out of its shell toward the eye while the rest of the system clears, and only then SHALL the overlay hide, and the focus SHALL run once that layer is gone. Every move SHALL start from the picture as it is, so a key pressed during a move never makes the picture jump. Once the picture is at rest, the selected electron SHALL swing slowly along its shell, small enough that its title stays readable, and the halo SHALL breathe. Those two clocks SHALL also drive a corona around the nucleus, two filaments on its rim, a shimmer that walks out through the shells and back, and a slight brightening of the dust on the orbit. No other clock SHALL run at rest, and that motion MUST NOT delay a key.

#### Scenario: Opening settles out of a spin

- **GIVEN** workspace 3 is active
- **WHEN** the overlay opens
- **THEN** the orbit MUST turn and come to rest with workspace 3 as the nucleus while the system grows toward the eye
- **AND** the overlay MUST NOT first show the system at rest and fade it in

#### Scenario: Moving right turns the orbit

- **GIVEN** the overlay rests on workspace 2 of workspaces 1, 2, and 3
- **WHEN** the operator presses `l`
- **THEN** over about 400 ms workspace 3 MUST swing round from the right of the orbit to the front and grow into the nucleus while workspace 2 shrinks back onto the orbit to the left
- **AND** workspace 2's shells MUST fold into it and workspace 3's shells MUST unfurl out of it

#### Scenario: Going deeper steps outward

- **GIVEN** the overlay rests on a workspace with three apps and its front app selected
- **WHEN** the operator presses `j`
- **THEN** the second app's shell MUST ease inward until it is the tight, bright shell
- **AND** the front app's shell MUST sink onto the nucleus and its satellite MUST fade

#### Scenario: Coming back steps inward

- **GIVEN** the overlay rests on the second app of a workspace with three apps
- **WHEN** the operator presses `k`
- **THEN** the front app's shell MUST rise out of the nucleus and become the tight, bright shell again
- **AND** the second and third apps' shells MUST ease back out, wider and dimmer

#### Scenario: Cycling past the last workspace turns one step

- **GIVEN** the overlay rests on workspace 3 of workspaces 1, 2, and 3
- **WHEN** the operator presses `l`
- **THEN** over about 400 ms the orbit MUST turn one step forward, as a move from workspace 2 to workspace 3 does, and workspace 1 MUST swing in from the right and grow into the nucleus while workspace 3 shrinks back to the left
- **AND** the orbit MUST NOT turn the long way round through workspace 2
- **AND** at rest workspaces 2 and 3 MUST sit in id order to the right of workspace 1

#### Scenario: Cycling past the deepest app steps once

- **GIVEN** the overlay rests on the third and deepest app of a workspace with three apps
- **WHEN** the operator presses `j`
- **THEN** the front app's shell MUST ease inward one step until it is the tight, bright shell while the third app's shell sinks onto the nucleus
- **AND** the shells MUST NOT ease through the second app's shell on the way

#### Scenario: A still overlay stays quiet

- **GIVEN** the overlay is open and at rest
- **WHEN** no key is pressed
- **THEN** the selected electron MUST swing along its shell and the halo MUST breathe, and the corona, the filaments, the shell shimmer, and the orbit dust MUST move only with those two clocks

### Requirement: One navigator component serves every host

The navigator's state, keys, and commands SHALL live in one component, `quickshell/space-navigator/SpaceNavigator.qml`, which draws only through `SpaceStage`. The overlay's `shell.qml` SHALL host that component in its panel and MUST NOT draw a stage or keep navigator state of its own. Another Quickshell shell MAY host the same component: the host SHALL name the tesseract binary whose space commands run, show the navigator by calling `open()`, pass it the keys, hide its own window when the navigator asks before a focus, a move, a new workspace, or a close, and close when the navigator has started one of them, or when Escape or `q` is pressed with no window carried. The component MUST NOT hide a window, quit, or read its binary from the environment, and MUST NOT run `hyprctl`. A host with its own backdrop MAY clear the void; every host SHALL show the same picture and take the same keys.

#### Scenario: The overlay hosts the one component

- **GIVEN** the overlay files tesseract installs
- **WHEN** they are read
- **THEN** only `SpaceNavigator.qml` MUST instantiate `SpaceStage`
- **AND** `shell.qml` MUST instantiate `SpaceNavigator`

#### Scenario: A host hides before a focus

- **GIVEN** a shell hosts the navigator and the operator presses Enter or Ctrl+M on an app
- **WHEN** the satellite has rushed
- **THEN** the navigator MUST ask its host to hide before it runs `tesseract space focus`
- **AND** it MUST tell its host to close once that command is started, and the command MUST dispatch only after the host layer is gone

#### Scenario: Escape in a host

- **GIVEN** a shell hosts the navigator and no window is carried
- **WHEN** the operator presses Escape or `q`
- **THEN** the navigator MUST ask its host to close
- **AND** it MUST NOT run `tesseract space focus` or `tesseract space move`

### Requirement: The terminal navigator is the fallback

When the graphical navigator cannot run, because its files are not installed, `quickshell` is not on `PATH`, or Quickshell exits with an error, and both stdin and stdout are terminals, `tesseract open space` SHALL open a terminal navigator in the session browser's dense keyboard style. It SHALL show the same X axis and Z axis, each app with its class and title, start at the same place, take the same keys, and focus a window only on Enter or Ctrl+M, through the same check and dispatches as `tesseract space focus`, after the terminal navigator exits. `n` and `dd` SHALL exit it and then run the checks and dispatches of `tesseract space new` and `tesseract space close` as "The navigators add a workspace with n and close one with dd" requires. It SHALL take the same shift mode: the first `s` picks up the selected app, `h`, `j`, `k`, and `l` carry it, its footer says `SHIFT`, Escape or `q` cancels, and Enter or Ctrl+M does nothing while a window is carried. A second `s` in a new place SHALL exit the terminal navigator and then move the window through the same check and dispatch as `tesseract space move`, followed, where the overlay would focus it, by the same check and dispatches as `tesseract space focus`. Without a terminal, `tesseract open space` SHALL exit non-zero with the graphical navigator's error.

#### Scenario: Quickshell is missing in a terminal

- **GIVEN** `quickshell` is not on `PATH`, stdin and stdout are terminals, and Hyprland reports workspaces 1, 2, and 3 with 3 active
- **WHEN** the operator runs `tesseract open space`
- **THEN** the terminal navigator MUST open with workspace 3's front app selected

#### Scenario: Terminal keys choose, Enter focuses

- **GIVEN** the terminal navigator has workspace 3's front app selected
- **WHEN** the operator presses `h`, then `j`, then Enter
- **THEN** no focus MUST happen before Enter
- **AND** after the navigator exits, tesseract MUST focus workspace 2 and its second app

#### Scenario: Terminal keys cycle

- **GIVEN** the terminal navigator shows workspaces 1, 2, and 3, and workspace 2 has three apps
- **WHEN** the operator presses `h` on workspace 1, `l` on workspace 3, `k` on workspace 2's front app, or `j` on its third app
- **THEN** it MUST select workspace 3, workspace 1, workspace 2's third app, or workspace 2's front app, in that order

#### Scenario: Terminal shift mode

- **GIVEN** the terminal navigator shows workspaces 1, 2, and 3 with workspace 1's front app `0x1a` selected
- **WHEN** the operator presses `s`, then `h`, then `s`
- **THEN** nothing MUST be dispatched before the second `s`
- **AND** after the navigator exits, hyprctl MUST receive `dispatch 'hl.dsp.window.move({ workspace = "3", window = "address:0x1a" })'` and no other dispatch

#### Scenario: Terminal shift cancel

- **GIVEN** the terminal navigator has workspace 3's second app selected
- **WHEN** the operator presses `s`, `h`, `j`, and then Escape
- **THEN** workspace 3's second app MUST be selected again with every app in its old place
- **AND** nothing MUST be dispatched

#### Scenario: Terminal dismiss

- **GIVEN** the terminal navigator is open
- **WHEN** the operator presses `q` or Escape
- **THEN** it MUST exit without any `hyprctl dispatch`

### Requirement: The usage string lists the space forms

The tesseract usage string SHALL list `tesseract open space`, `tesseract space list`, `tesseract space new`, `tesseract space focus <workspace-id> <address>`, `tesseract space move <workspace-id> <address>`, and `tesseract space close <workspace-id>` alongside the existing forms, and every existing command SHALL keep its behavior.

#### Scenario: An invalid command shows the space forms

- **GIVEN** any desktop
- **WHEN** the operator runs `tesseract open nowhere`
- **THEN** it MUST exit non-zero with a usage error that lists `tesseract open space`, `tesseract space list`, `tesseract space new`, `tesseract space focus <workspace-id> <address>`, `tesseract space move <workspace-id> <address>`, and `tesseract space close <workspace-id>`

### Requirement: tesseract space new adds a workspace

`tesseract space new` SHALL read `hyprctl workspaces -j` and take the id one higher than the highest positive workspace id it reports, or 1 when none is positive. Lower ids that are free SHALL NOT be reused. It SHALL then run exactly one dispatch, `hyprctl dispatch 'hl.dsp.focus({ workspace = "<id>" })'`, which makes Hyprland create that workspace and land on it. It MUST NOT move any window, and MUST NOT run `hl.dsp.window.move`, `movetoworkspacesilent`, `focuswindow`, or `hyprctl keyword`. With `TESSERACT_SPACE_WAIT_LAYER=1` it SHALL dispatch only once the host layer is gone. A dispatch that exits non-zero or replies with anything other than `ok` MUST make the command exit non-zero. On success it SHALL print the new workspace id as JSON.

#### Scenario: A workspace past the highest id

- **GIVEN** `hyprctl workspaces -j` reports workspace ids -98 (`special:musica-hidden`), 3, 1, 2, 4, and -1337 (`name:scratch`)
- **WHEN** the operator runs `tesseract space new`
- **THEN** hyprctl MUST receive `dispatch 'hl.dsp.focus({ workspace = "5" })'` and no other dispatch
- **AND** the command MUST print `{"workspace":5}`

#### Scenario: A gap is not reused

- **GIVEN** `hyprctl workspaces -j` reports workspaces 1 and 7
- **WHEN** the operator runs `tesseract space new`
- **THEN** it MUST focus workspace 8

#### Scenario: New waits for the host layer

- **GIVEN** `TESSERACT_SPACE_WAIT_LAYER=1` and `hyprctl layers -j` still shows `omarchy-launcher`
- **WHEN** `tesseract space new` runs
- **THEN** it MUST read `hyprctl layers -j` again until the launcher is gone, and only then dispatch the focus

### Requirement: tesseract space close closes the apps of one workspace

`tesseract space close <workspace-id>` SHALL accept only a positive integer `<workspace-id>`. It SHALL read the space afresh as `tesseract space list` does. A workspace that is not on the X axis, and the only workspace on the X axis, MUST be refused before any dispatch. Otherwise, once the host layer is gone when `TESSERACT_SPACE_WAIT_LAYER=1`, it SHALL run one dispatch for each app listed on that workspace, `hyprctl dispatch 'hl.dsp.window.close({ window = "address:<address>" })'`, the graceful close request, front app first.

It MUST NOT run `hl.dsp.window.kill`, `closewindow`, `focuswindow`, `movetoworkspacesilent`, or `hyprctl keyword`, and MUST NOT send a second close to any window. It MUST NOT close a window on another workspace, a window on a special workspace, a hidden or unmapped window, the launcher, or any layer-shell surface. A close that exits non-zero or replies with anything other than `ok` SHALL NOT stop the other closes, and it SHALL make the command exit non-zero once they are sent.

When the closed workspace was the active one, the command SHALL read `hyprctl clients -j` until no mapped window is left on that workspace, for at most about 1.5 s. If none is left, it SHALL focus the nearest other workspace on the X axis, the next lower id or else the next higher, with `hl.dsp.focus({ workspace = "<id>" })`, so Hyprland drops the empty workspace. If a window is still mapped there, it SHALL leave that workspace focused and close nothing more. A closed workspace that was not the active one SHALL get no focus dispatch. On success it SHALL print the workspace id, the addresses it closed, and any workspace it focused, as JSON.

#### Scenario: Closing a background workspace

- **GIVEN** the active workspace is 3, and workspace 1 lists the apps `0x55d0000000f6` and then `0x55d0000000b2` and also holds the unmapped window `0x55d000000118`
- **WHEN** the operator runs `tesseract space close 1`
- **THEN** hyprctl MUST receive `dispatch 'hl.dsp.window.close({ window = "address:0x55d0000000f6" })'` and then `dispatch 'hl.dsp.window.close({ window = "address:0x55d0000000b2" })'`
- **AND** it MUST receive no other dispatch, none for `0x55d000000118`, and no focus

#### Scenario: Closing the active workspace lands on the next lower one

- **GIVEN** the active workspace is 3 of workspaces 1, 2, 3, and 4, and both of its apps close when asked
- **WHEN** the operator runs `tesseract space close 3`
- **THEN** hyprctl MUST receive the two closes and then `dispatch 'hl.dsp.focus({ workspace = "2" })'`

#### Scenario: The lowest active workspace lands on the next higher one

- **GIVEN** the active workspace is 1 of workspaces 1, 2, 3, and 4, and its apps close when asked
- **WHEN** the operator runs `tesseract space close 1`
- **THEN** it MUST focus workspace 2 after the closes

#### Scenario: A window that stays keeps the workspace

- **GIVEN** the active workspace is 3 and one of its apps raises a save dialog instead of closing
- **WHEN** the operator runs `tesseract space close 3`
- **THEN** hyprctl MUST receive one close per app and no focus dispatch
- **AND** nothing MUST be killed or closed a second time

#### Scenario: The only workspace is refused

- **GIVEN** workspace 1 is the only workspace on the X axis
- **WHEN** the operator runs `tesseract space close 1`
- **THEN** the command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: A workspace off the axis or a malformed id is refused

- **GIVEN** a window reports workspace 7, which `hyprctl workspaces -j` does not report
- **WHEN** the operator runs `tesseract space close 7`, `tesseract space close 0`, or `tesseract space close special`
- **THEN** each command MUST exit non-zero
- **AND** hyprctl MUST NOT receive any dispatch

#### Scenario: Close waits for the host layer

- **GIVEN** `TESSERACT_SPACE_WAIT_LAYER=1` and `hyprctl layers -j` still shows `omarchy-launcher`
- **WHEN** `tesseract space close 2` runs
- **THEN** it MUST send no close until the launcher is gone

### Requirement: The navigators add a workspace with n and close one with dd

In the graphical navigator and the terminal navigator, with no window carried, bare `n` SHALL add a workspace through `tesseract space new`, and the new workspace SHALL become the selected one. Bare `d` followed by a second bare `d` within about 400 ms SHALL close the selected workspace through `tesseract space close <workspace-id>`, and that workspace SHALL leave the orbit. In the graphical navigator, both SHALL take the path of Enter: the navigator SHALL ask its host to hide, start the command in its own session with `TESSERACT_SPACE_WAIT_LAYER=1`, and tell its host to close once it is started. The operator SHALL land on the new workspace, and a save dialog that closing raises SHALL be reachable. The terminal navigator SHALL exit and then run the same command.

A single `d`, Ctrl+D, Shift+D, a held `d` that only repeats, and a `d` followed by any other key MUST NOT close anything, and that other key SHALL do its own job. While a window is carried, `n` and `d` SHALL do nothing. With one workspace on the X axis, `dd` SHALL do nothing. Bare `n` and `dd` MUST NOT change Hyprland except through these commands. A host SHALL treat `n` and `dd` as it treats Enter, so a host that remembers a confirm, such as the Super+T launcher, still reopens on the space navigator.

The graphical footer at rest SHALL read `H L  WORKSPACE      K J  APP      ENTER  FOCUS      N  NEW      DD  CLOSE      Q  CLOSE`. The terminal footer at rest SHALL read `enter focus  h/l workspace  k/j app  n new  dd close  q quit`, broken onto a second line before `n new` when the terminal is narrower than that line. The footers while carrying SHALL NOT name `n` or `dd`.

#### Scenario: n lands on a new workspace

- **GIVEN** workspaces 1, 2, 3, and 4, and the graphical navigator resting on workspace 3
- **WHEN** the operator presses `n`
- **THEN** workspace 5 MUST be the selected workspace, with no apps
- **AND** the navigator MUST ask its host to hide and start `tesseract space new` with `TESSERACT_SPACE_WAIT_LAYER=1` in its own session, and then tell the host to close
- **AND** no window MUST move

#### Scenario: dd closes the selected workspace

- **GIVEN** the graphical navigator rests on workspace 2 of workspaces 1, 2, and 3
- **WHEN** the operator presses `d` and then `d` within 400 ms
- **THEN** workspace 2 MUST leave the orbit
- **AND** the navigator MUST ask its host to hide and start `tesseract space close 2` with `TESSERACT_SPACE_WAIT_LAYER=1`, and then tell the host to close

#### Scenario: A lone d closes nothing

- **GIVEN** the graphical navigator rests on workspace 2
- **WHEN** the operator presses `d`, waits more than 400 ms, and presses `d` once more
- **THEN** nothing MUST be closed or dispatched
- **AND** the later `d` MUST arm a new 400 ms window

#### Scenario: A d before another key

- **GIVEN** the graphical navigator rests on workspace 2 of workspaces 1, 2, and 3
- **WHEN** the operator presses `d` and then `l`
- **THEN** workspace 3 MUST be selected and nothing MUST be closed
- **AND** a `d` right after the `l` MUST only arm a new window

#### Scenario: Ctrl+D and a held d close nothing

- **GIVEN** the graphical navigator rests on a workspace with apps
- **WHEN** the operator presses Ctrl+D twice, or holds `d` so that it repeats
- **THEN** nothing MUST be closed or dispatched

#### Scenario: n and dd wait while an app is carried

- **GIVEN** the graphical navigator carries an app
- **WHEN** the operator presses `n`, or `d` twice
- **THEN** nothing MUST be added, closed, or dispatched, and the app MUST stay carried

#### Scenario: The only workspace stays

- **GIVEN** workspace 1 is the only workspace on the X axis
- **WHEN** the operator presses `d` twice
- **THEN** nothing MUST be closed or dispatched

#### Scenario: The terminal navigator adds and closes

- **GIVEN** the terminal navigator rests on workspace 2 of workspaces 1, 2, and 3
- **WHEN** the operator presses `n`, or presses `d` twice within 400 ms
- **THEN** the terminal navigator MUST exit and then run the checks and dispatches of `tesseract space new`, or of `tesseract space close 2`

#### Scenario: The footers name the keys

- **GIVEN** a navigator at rest with no app carried
- **WHEN** its footer is drawn
- **THEN** the graphical footer MUST read `H L  WORKSPACE      K J  APP      ENTER  FOCUS      N  NEW      DD  CLOSE      Q  CLOSE`
- **AND** the terminal footer MUST read `enter focus  h/l workspace  k/j app  n new  dd close  q quit` on a terminal wide enough for it, and break before `n new` on a narrower one

### Requirement: A host can bring the navigator back to the place it left

The navigator SHALL report where its selection rests through `place()`. The result SHALL be the selected workspace's id and the lit app's address. The address SHALL be empty on a workspace with no apps, and the workspace SHALL be 0 before the space is read. A host SHALL read `place()` only after `leave()` has returned true. A carried app is then back where it was picked up, and the place is that one.

A host MAY set `restoreWorkspace` and `restoreAddress` before `open()`. When the host does, the navigator SHALL open on that workspace and that app. When that workspace is gone, the navigator SHALL open on the nearest remaining workspace on the X axis: the next lower id, or else the next higher. When that address is not an app of the workspace it opens on, it SHALL light that workspace's front app. The navigator SHALL set the column, the app, `columnSteps`, and `layerSteps` to that place before the picture arrives, so the orbit settles onto it and does not turn in from the active workspace.

With no place set, the navigator SHALL open on the active workspace's front app, or on the first workspace when the active one is not on the X axis. Moves after opening SHALL start from the place it opened on, with their usual wrap.

#### Scenario: Back to a remembered app

- **GIVEN** a host set `restoreWorkspace` 2 and `restoreAddress` `0x2b`, and workspace 2 lists `0x2a` and then `0x2b`
- **WHEN** the navigator opens on workspaces 1, 2, 3, and 4 with workspace 3 active
- **THEN** workspace 2 and its app `0x2b` MUST be lit
- **AND** `columnSteps` MUST be 1 and `layerSteps` 1

#### Scenario: A remembered workspace that is gone

- **GIVEN** a host set `restoreWorkspace` 3
- **WHEN** the navigator opens on workspaces 1, 2, and 4, or on workspaces 4 and 7
- **THEN** it MUST light workspace 2's front app, or workspace 4's front app

#### Scenario: A remembered app that is gone

- **GIVEN** a host set `restoreWorkspace` 2 and `restoreAddress` `0x2c`, and workspace 2 lists `0x2a` and `0x2b`
- **WHEN** the navigator opens
- **THEN** workspace 2's front app `0x2a` MUST be lit

#### Scenario: Nothing remembered

- **GIVEN** no host set a place
- **WHEN** the navigator opens with workspace 3 active
- **THEN** workspace 3's front app MUST be lit

#### Scenario: The place after a carry

- **GIVEN** the navigator carries `0x3a`, picked up from workspace 3's front, to workspace 2
- **WHEN** the host calls `leave()` and then `place()`
- **THEN** the place MUST be workspace 3 and `0x3a`

#### Scenario: Moving from a remembered place

- **GIVEN** the navigator opened on workspace 2's app `0x2b` of workspaces 1, 2, 3, and 4
- **WHEN** the operator presses `l`, and then `h` and `k`
- **THEN** `l` MUST light workspace 3's front app
- **AND** `h` and `k` MUST light workspace 2 and then its deepest app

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

