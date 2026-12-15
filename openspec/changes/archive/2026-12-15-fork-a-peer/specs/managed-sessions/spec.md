## ADDED Requirements

### Requirement: tesseract fork hands a peer's agent to c3po in this pane

`tesseract fork <session> <position>` SHALL take the same address as `tesseract resolve peer`. It SHALL refuse, with a non-zero exit and nothing created, a missing or extra word, a position that is not a positive number, the session `root`, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, and an address `tesseract resolve peer` refuses. Otherwise it SHALL exec `c3po fork <session> <position>` in its own process, so the agent c3po starts takes this pane. It SHALL NOT call `tesseract fork` back, create a tmux session, split a pane, or kill, move, or close a pane. c3po SHALL start the agent.

#### Scenario: A fork from another managed session

- **GIVEN** managed sessions `abc` and `xyz`, with this pane in `xyz`
- **WHEN** the operator runs `tesseract fork abc 1`
- **THEN** tesseract SHALL exec `c3po fork abc 1`
- **AND** no tmux session SHALL be created

#### Scenario: A missing position

- **WHEN** the operator runs `tesseract fork abc`
- **THEN** it SHALL exit non-zero and SHALL NOT run c3po or create a session

#### Scenario: Root is not a target

- **WHEN** the operator runs `tesseract fork root 1`
- **THEN** it SHALL exit non-zero and SHALL NOT run c3po
