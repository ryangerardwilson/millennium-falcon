## MODIFIED Requirements

### Requirement: The root session is permanent once made
`tesseract ensure root` SHALL make a session named `root`, managed with kind `root`, whose panes are root peers. Once made, tesseract SHALL refuse to kill or rename it, SHALL refuse any other session the name `root`, and SHALL remake it on restore, on attach, and when any session closes. Root panes SHALL keep red pane borders. Tesseract SHALL NOT set a root window or pane background. `ensure root` and `enforce root` SHALL clear a leftover root `window-style` and a leftover pane `window-style`.

#### Scenario: Root comes back
- **GIVEN** the root session was made
- **WHEN** it is killed and tesseract restores sessions
- **THEN** a session named `root` SHALL exist again

#### Scenario: Root keeps its name
- **WHEN** something renames `root` and `tesseract enforce root` runs
- **THEN** the session SHALL be named `root` again

#### Scenario: A leftover root fill is cleared
- **GIVEN** the root window has `window-style` `bg=#1c1026`
- **WHEN** `tesseract enforce root` runs
- **THEN** the root window SHALL have no `window-style`

## REMOVED Requirements

### Requirement: Root panes are handed to c3po
### Requirement: One key releases a pending request
### Requirement: The approval view lists and decides root requests
