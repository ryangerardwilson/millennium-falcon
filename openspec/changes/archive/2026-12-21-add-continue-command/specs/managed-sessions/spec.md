## ADDED Requirements

### Requirement: tesseract continue opens a continuation pane in the same managed session

`tesseract continue <agent>` and `tesseract continue <session> <position> <agent>` SHALL accept `grok`, `claude`, `codex`, or `agy` as `<agent>`.

`tesseract continue <agent>` SHALL resolve the caller's live `TMUX_PANE` to its managed session and left-to-right position in that session's row. `tesseract continue <session> <position> <agent>` SHALL target `<session>` and `<position>` even when run from a shell pane in another session, and SHALL open the new pane in `<session>`.

Both forms SHALL refuse, exiting non-zero and creating no pane, peer, or session: a missing agent, an unknown agent, extra or invalid arguments, `super` as the source session, a process with `C3PO_SESSION` set, running outside tmux (for the one-argument form), a pane or address that is not in a live managed session, a pane that is not running a live `grok`, `claude`, `codex`, or `agy` conversation, and a source with no conversation to continue. Before modifying tmux, `tesseract continue` SHALL verify the source and conversation with `k2so continue --check <session> <position> <agent>`.

When the check succeeds, `tesseract continue` SHALL add a new pane at the right of `<session>`'s row using the existing add-pane and row enforcement behavior, SHALL start `k2so continue <session> <position> <agent>` in that new pane, SHALL leave the source pane running, and SHALL NOT create a new tmux session.

The managed tmux source (`tmux/tmux.conf.d/40-pane-controls.conf`) SHALL include a prefix menu binding (`bind f`) that runs `tesseract continue <agent>` for the active pane (`#{pane_id}`) with choices `claude`, `codex`, `grok`, and `agy`.

#### Scenario: Continuing the active pane opens a new pane in the same session

- **GIVEN** managed session `abc` has one live agent pane at `abc 1` and `k2so continue --check abc 1 claude` succeeds
- **WHEN** the operator runs `tesseract continue claude` from `abc 1`
- **THEN** `abc` SHALL have two panes side by side, with `abc 1` still running
- **AND** the new pane at `abc 2` SHALL run `k2so continue abc 1 claude`
- **AND** no new tmux session SHALL be created

#### Scenario: Continuing by address opens the new pane in the target session

- **GIVEN** managed sessions `abc` and `xyz`, with the operator's shell pane in `xyz` and `k2so continue --check abc 1 agy` succeeds
- **WHEN** the operator runs `tesseract continue abc 1 agy`
- **THEN** `abc` SHALL gain the new pane running `k2so continue abc 1 agy`
- **AND** `xyz` SHALL keep its existing pane count

#### Scenario: A refused source creates nothing

- **GIVEN** managed session `abc` with one pane and `k2so continue --check abc 1 grok` fails because the pane has no live conversation
- **WHEN** the operator runs `tesseract continue grok` from `abc 1`
- **THEN** the command SHALL exit non-zero
- **AND** `abc` SHALL still have one pane and no new peer SHALL be opened

#### Scenario: Invalid agent and super session are refused

- **WHEN** the operator runs `tesseract continue` or `tesseract continue bogus` or `tesseract continue super 1 claude`
- **THEN** the command SHALL exit non-zero, SHALL NOT call `k2so`, and SHALL create no pane or session
