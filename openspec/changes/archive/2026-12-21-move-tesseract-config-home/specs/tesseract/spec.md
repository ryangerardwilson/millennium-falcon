## ADDED Requirements

### Requirement: Tesseract config lives in the tesseract home

Tesseract config SHALL live in `~/.tesseract/config`. The desk list SHALL be `~/.tesseract/config/desks.json`, unless `TESSERACT_DESKS` names another file. The Slack desk config SHALL be `~/.tesseract/config/slack.toml`. Install SHALL create `~/.tesseract/config`. When `~/.tesseract/config/desks.json` is absent and `~/.config/tesseract/desks.json` exists, install SHALL move that file to the new path. When `~/.tesseract/config/slack.toml` is absent and `~/.config/tesseract/slack.toml` exists, install SHALL move that file to the new path. Install MUST NOT leave `~/.config/tesseract` as the config directory.

#### Scenario: Install moves the old desk file

- **GIVEN** `~/.config/tesseract/desks.json` exists and `~/.tesseract/config/desks.json` does not
- **WHEN** the operator installs tesseract
- **THEN** `~/.tesseract/config/desks.json` MUST hold that desk list
- **AND** `~/.config/tesseract/desks.json` MUST be gone

#### Scenario: Slack refresh reads the new config

- **GIVEN** `~/.tesseract/config/slack.toml` sets `refresh = "15m"`
- **WHEN** the operator installs tesseract
- **THEN** the Slack timer MUST use that refresh interval
