## ADDED Requirements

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
