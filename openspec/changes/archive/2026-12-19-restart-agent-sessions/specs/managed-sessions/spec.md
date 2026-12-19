## ADDED Requirements

### Requirement: Restart sessions resumes every live agent
`tesseract restart sessions` SHALL restart every live pane that is running `claude`, `codex`, or `grok`, and SHALL resume that pane's conversation. A Grok pane SHALL start in the workspace directory that stored the session. The pane named by `TMUX_PANE` SHALL be left alone. A pane with no agent SHALL be left alone. An agent pane whose conversation id cannot be read SHALL be left running, SHALL be named in the output, and the command SHALL exit 1. The command SHALL NOT kill a tmux session. `tesseract list peers` SHALL still not restart a Session.

#### Scenario: A stale Grok pane is resumed
- **GIVEN** pane `root 1` is running Grok session `g1` from workspace `/work`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `grok --resume g1` in `/work`

#### Scenario: The caller's pane is left alone
- **GIVEN** the operator runs `tesseract restart sessions` in an agent pane
- **WHEN** the command runs
- **THEN** that pane SHALL keep its agent
- **AND** the output SHALL say that pane was skipped

#### Scenario: A shell pane is left alone
- **GIVEN** a pane is running only a shell
- **WHEN** the operator runs `tesseract restart sessions`
- **THEN** that pane SHALL still be running the shell
