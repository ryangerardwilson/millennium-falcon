## ADDED Requirements

### Requirement: install.sh replaces the binary by rename

`install.sh from <directory>` SHALL build `./cmd/tesseract` to a temp file in `~/.tesseract/bin` and SHALL rename that file onto `~/.tesseract/bin/tesseract`. `install.sh from <file>` SHALL copy the binary to a temp file in that directory and SHALL rename it onto `~/.tesseract/bin/tesseract`. The installer MUST NOT write the live binary in place. When the build or the copy fails, the installed binary SHALL stay as it was.

#### Scenario: A source install renames the new binary into place

- **GIVEN** a clean checkout on `origin/main`
- **WHEN** the operator runs `./install.sh from <checkout>`
- **THEN** `~/.tesseract/bin/tesseract` SHALL be the newly built binary
- **AND** the installer SHALL NOT have written that path until the rename

#### Scenario: A failed build leaves the installed binary

- **GIVEN** `~/.tesseract/bin/tesseract` is already installed
- **WHEN** `./install.sh from <checkout>` fails while building
- **THEN** the installed binary SHALL be unchanged
