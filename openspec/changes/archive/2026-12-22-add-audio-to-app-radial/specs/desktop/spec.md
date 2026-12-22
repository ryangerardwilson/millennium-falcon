## ADDED Requirements

### Requirement: The app radial opens Omarchy's default Audio panel
The installed `desktop/quickshell/omarchy-launcher/apps.json` SHALL include an `Audio` entry (rendered uppercase as `AUDIO` by `OrbitTile.qml`) whose `exec` runs `omarchy-shell shell summon omarchy.audio '{}'`.

#### Scenario: Audio entry summons omarchy.audio
- **GIVEN** `desktop/quickshell/omarchy-launcher/apps.json` is installed
- **WHEN** the user selects `AUDIO` from the `Super+A` app radial
- **THEN** it MUST invoke `omarchy-shell shell summon omarchy.audio '{}'`
