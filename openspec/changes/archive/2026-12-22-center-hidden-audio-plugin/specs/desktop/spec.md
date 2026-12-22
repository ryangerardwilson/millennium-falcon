## MODIFIED Requirements

### Requirement: The app radial opens Omarchy's default Audio panel
The installed `desktop/quickshell/omarchy-launcher/apps.json` SHALL include an `Audio` entry (rendered uppercase as `AUDIO` by `OrbitTile.qml`) whose `exec` runs `omarchy-shell shell summon omarchy.audio '{}'`.

Tesseract SHALL ship `desktop/omarchy/plugins/tesseract.audio/` cloned from `omarchy.audio` (`"omarchy": { "clonedFrom": "omarchy.audio" }`) so that:
- No Audio icon appears in the top bar (`BarIconButton` is hidden at `0x0`).
- When summoned via `Super+A` (`AUDIO`) or `Super+Ctrl+A`, the Audio `KeyboardPanel` opens centered on the active screen (`centerOnBar: true` with vertical `gap` computed from `panel.screenH`, `panel.contentHeight`, and `panel.barThickness`).
- Multi-port PipeWire sinks (such as built-in analog `Speakers` and 3.5mm jack `Headphones`) are listed as selectable output entries and switch both default sink and active port via `pactl set-sink-port`.

`install.sh` SHALL install `desktop/omarchy/plugins/tesseract.*` into `~/.config/omarchy/plugins/`.

#### Scenario: Audio entry summons omarchy.audio
- **GIVEN** `desktop/quickshell/omarchy-launcher/apps.json` and `desktop/omarchy/plugins/tesseract.audio/` are installed
- **WHEN** the user selects `AUDIO` from the `Super+A` app radial
- **THEN** it MUST invoke `omarchy-shell shell summon omarchy.audio '{}'`
- **AND** `tesseract.audio` MUST hide its top-bar button (`visible: false`, `0x0`), center its `KeyboardPanel` on screen, and support selecting individual ports on multi-port sinks
