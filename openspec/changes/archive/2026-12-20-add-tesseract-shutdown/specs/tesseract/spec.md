## ADDED Requirements

### Requirement: tesseract shutdown saves before it powers off

`tesseract shutdown` SHALL save with the same steps, in the same order, as `tesseract reboot`. When any step fails, or any name keep tracks is not caught up when the wait ends, it SHALL print what failed, naming each lagging database, and SHALL NOT power off. After a clean save it SHALL print one line naming the session snapshot and each saved database, then run `sync` and `systemctl poweroff`. It SHALL NOT force a poweroff; a refused `systemctl poweroff` SHALL be reported with a non-zero exit. It SHALL NOT print file contents, tokens, or rows. `tesseract reboot` SHALL still reboot.

#### Scenario: A failed snapshot stops the shutdown
- **GIVEN** the session snapshot or its upload fails
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** the failure SHALL be printed, nebula SHALL NOT be called, and the machine SHALL NOT power off

#### Scenario: A lagging database stops the shutdown
- **GIVEN** `nebula keep status` still shows `nlp` as not `ok` after the flush wait
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** `nlp` SHALL be printed and the machine SHALL NOT power off

#### Scenario: A clean save powers off
- **GIVEN** the snapshot is uploaded and every keep name is `ok` after the flush
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** it SHALL print what was saved, run `sync`, and then run `systemctl poweroff`

#### Scenario: A refused poweroff is reported
- **GIVEN** a clean save and polkit refuses `systemctl poweroff`
- **WHEN** the operator runs `tesseract shutdown`
- **THEN** it SHALL say the poweroff was refused and exit non-zero
