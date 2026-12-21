## ADDED Requirements

### Requirement: The files launcher opens Folio
The installed `launch-or-focus.sh` SHALL treat `files` as Folio. It MUST focus an existing Folio window when one is already mapped, and otherwise MUST open `/usr/bin/folio`. It MUST NOT launch Flea. The Apps tile for the file manager SHALL be named `Files` and SHALL run `launch-or-focus.sh files`.

#### Scenario: Files opens Folio
- **GIVEN** the tesseract launcher is installed
- **WHEN** `launch-or-focus.sh files` runs
- **THEN** it MUST focus or open Folio
- **AND** it MUST NOT launch `/usr/bin/flea`
