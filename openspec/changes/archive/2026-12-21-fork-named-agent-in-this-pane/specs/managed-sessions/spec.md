## MODIFIED Requirements

### Requirement: tesseract fork hands a peer's agent to c3po in this pane
`tesseract fork <session> <position>` SHALL take the same address as `tesseract resolve peer`. It SHALL refuse, with a non-zero exit and nothing created, a missing or extra word, a position that is not a positive number, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, and an address `tesseract resolve peer` refuses. The session `super` SHALL be a valid source. Otherwise it SHALL exec `k2so fork <session> <position>` in its own process, so the agent k2so starts takes this pane. It SHALL NOT call `tesseract fork` back, create a tmux session, split a pane, or kill, move, or close a pane. k2so SHALL start the agent.

`tesseract fork <session> <position> <agent>` SHALL accept only `claude`, `grok`, `agy`, or `codex` as `<agent>`. It SHALL refuse, with a non-zero exit and no pane, peer, or session created: an unknown agent, extra words, a position that is not a positive number, a process with `C3PO_SESSION` set, a process outside tmux, a `TMUX_PANE` that is not a live pane, an address `tesseract resolve peer` refuses, or a source that `k2so fork --check <session> <position> <agent>` refuses. The session `super` SHALL be a valid source. Before starting the agent, it SHALL verify the source and conversation with `k2so fork --check <session> <position> <agent>`. When the check succeeds, it SHALL exec `k2so fork <session> <position> <agent>` in its own process, so the agent takes this pane. It SHALL NOT add a pane, create a tmux session, or print a pane id. The source pane SHALL keep running when this pane is not that source pane.

The managed tmux source (`tmux/tmux.conf.d/40-pane-controls.conf`) prefix menu (`bind f`) SHALL resolve the active pane's managed session and position and SHALL start `tesseract fork <session> <position> <agent>` in a new pane beside the active pane, with choices `claude`, `codex`, `grok`, and `agy`, so the active pane keeps running.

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
- **GIVEN** pane `super 1` resolves to a live peer
- **WHEN** the operator runs `tesseract fork super 1`
- **THEN** tesseract SHALL exec `k2so fork super 1`

#### Scenario: Super is not a target
- **GIVEN** pane `super 1` resolves to a live peer, `k2so fork --check super 1 agy` succeeds, and this pane is not `super 1`
- **WHEN** the operator runs `tesseract fork super 1 agy`
- **THEN** tesseract SHALL exec `k2so fork super 1 agy` in this process
- **AND** `super` SHALL NOT gain a pane and `super 1` SHALL keep running

#### Scenario: Named-agent fork opens a new pane in the target session
- **GIVEN** managed sessions `abc` and `xyz`, with the operator's shell pane in `xyz` and `k2so fork --check abc 1 agy` succeeds
- **WHEN** the operator runs `tesseract fork abc 1 agy`
- **THEN** tesseract SHALL exec `k2so fork abc 1 agy` in this process
- **AND** `abc` SHALL NOT gain a pane, `abc 1` SHALL keep running, and `xyz` SHALL keep its existing pane count
- **AND** no new tmux session SHALL be created

#### Scenario: A refused named-agent fork creates nothing
- **GIVEN** managed session `abc` with one pane and `k2so fork --check abc 1 grok` fails because the pane has no live conversation
- **WHEN** the operator runs `tesseract fork abc 1 grok`
- **THEN** the command SHALL exit non-zero
- **AND** `abc` SHALL still have one pane and no new peer or session SHALL be created

#### Scenario: Unknown agent and super are refused for named-agent fork
- **WHEN** the operator runs `tesseract fork abc 1 bogus`
- **THEN** the command SHALL exit non-zero, SHALL NOT call `k2so`, and SHALL create no pane or session

#### Scenario: Continue is not a command
- **WHEN** the operator runs `tesseract continue abc 1 claude`
- **THEN** the command SHALL exit non-zero and SHALL NOT call `k2so` or create a pane or session
