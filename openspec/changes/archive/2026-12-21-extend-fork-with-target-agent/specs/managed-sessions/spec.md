## MODIFIED Requirements

### Requirement: tesseract fork hands a peer's agent to c3po in this pane
`tesseract fork <session> <position>` SHALL take the same address as `tesseract resolve peer`. It SHALL refuse, with a non-zero exit and nothing created, a missing or extra word, a position that is not a positive number, the session `super`, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, and an address `tesseract resolve peer` refuses. Otherwise it SHALL exec `k2so fork <session> <position>` in its own process, so the agent k2so starts takes this pane. It SHALL NOT call `tesseract fork` back, create a tmux session, split a pane, or kill, move, or close a pane. k2so SHALL start the agent.

`tesseract fork <session> <position> <agent>` SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, with a non-zero exit and no pane, peer, or session created: an unknown agent, extra words, a position that is not a positive number, `super` as `<session>`, a process with `C3PO_SESSION` set, an address `tesseract resolve peer` refuses, or a source that `k2so fork --check <session> <position> <agent>` refuses. Before modifying tmux, `tesseract fork <session> <position> <agent>` SHALL verify the source and conversation with `k2so fork --check <session> <position> <agent>`. When the check succeeds, it SHALL add a new pane at the right of `<session>`'s row using the existing add-pane and row enforcement behavior, SHALL start `k2so fork <session> <position> <agent>` in that new pane, SHALL leave the source pane running, and SHALL NOT create a new tmux session.

The managed tmux source (`tmux/tmux.conf.d/40-pane-controls.conf`) prefix menu (`bind f`) SHALL resolve the active pane's managed session and position and SHALL run `tesseract fork <session> <position> <agent>` with choices `claude`, `codex`, `grok`, and `agy`.

`tesseract continue` SHALL NOT be a command.

#### Scenario: A fork from another managed session
- **GIVEN** managed sessions `abc` and `xyz`, with this pane in `xyz`
- **WHEN** the operator runs `tesseract fork abc 1`
- **THEN** tesseract SHALL exec `k2so fork abc 1`
- **AND** no tmux session SHALL be created

#### Scenario: A missing position
- **WHEN** the operator runs `tesseract fork abc`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so or create a session

#### Scenario: Root is not a target
- **WHEN** the operator runs `tesseract fork super 1`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so

#### Scenario: Super is not a target
- **WHEN** the operator runs `tesseract fork super 1`
- **THEN** it SHALL exit non-zero and SHALL NOT run k2so

#### Scenario: Named-agent fork opens a new pane in the target session
- **GIVEN** managed sessions `abc` and `xyz`, with the operator's shell pane in `xyz` and `k2so fork --check abc 1 agy` succeeds
- **WHEN** the operator runs `tesseract fork abc 1 agy`
- **THEN** `abc` SHALL gain a new pane at the right of its row running `k2so fork abc 1 agy`
- **AND** `abc 1` SHALL keep running and `xyz` SHALL keep its existing pane count
- **AND** no new tmux session SHALL be created

#### Scenario: A refused named-agent fork creates nothing
- **GIVEN** managed session `abc` with one pane and `k2so fork --check abc 1 grok` fails because the pane has no live conversation
- **WHEN** the operator runs `tesseract fork abc 1 grok`
- **THEN** the command SHALL exit non-zero
- **AND** `abc` SHALL still have one pane and no new peer or session SHALL be created

#### Scenario: Unknown agent and super are refused for named-agent fork
- **WHEN** the operator runs `tesseract fork abc 1 bogus` or `tesseract fork super 1 claude`
- **THEN** the command SHALL exit non-zero, SHALL NOT call `k2so`, and SHALL create no pane or session

#### Scenario: Continue is not a command
- **WHEN** the operator runs `tesseract continue abc 1 claude`
- **THEN** the command SHALL exit non-zero and SHALL NOT call `k2so` or create a pane or session

## REMOVED Requirements

### Requirement: tesseract continue opens a continuation pane in the same managed session

**Reason**: Cross-agent and named-agent continuation is consolidated under `tesseract fork <session> <position> [<agent>]` so `tesseract continue` is not a CLI command.

**Migration**: Use `tesseract fork <session> <position> <agent>`.
