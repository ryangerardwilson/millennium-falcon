## MODIFIED Requirements

### Requirement: Restart sessions resumes every live agent
`tesseract restart sessions` SHALL restart every live pane that is running `claude`, `codex`, `grok`, or `agy`, and SHALL resume that pane's conversation (`claude --resume <id>`, `codex [--profile <p>] resume <id>`, `grok --resume <id>`, or `agy --conversation <id>`). A Grok pane SHALL start in the workspace directory that stored the session. For `agy`, tesseract SHALL read the conversation id from the live process's open conversation/presence file descriptors or its `--conversation`/`--resume`/`-r` arguments. For `claude`, tesseract SHALL read the session id from its `--resume`/`-r` arguments, `~/.claude/sessions/<pid>.json`, or open project transcript file descriptors. The pane named by `TMUX_PANE` SHALL be left alone. A pane with no agent SHALL be left alone. An agent pane whose conversation id cannot be read SHALL be left running, SHALL be named in the output, and the command SHALL exit 1. The command SHALL NOT kill a tmux session. `tesseract list peers` SHALL still not restart a Session.

#### Scenario: A stale Grok pane is resumed
- **GIVEN** pane `super 1` is running Grok session `g1` from workspace `/work`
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

#### Scenario: A live Agy pane is resumed via its conversation id
- **GIVEN** pane `super 2` is running `agy` holding open `~/.gemini/antigravity-cli/presence/conv-1.lock`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `agy --conversation conv-1` in its current directory

#### Scenario: A live Claude pane is resumed via its session file
- **GIVEN** pane `abc 1` is running `claude` with `~/.claude/sessions/<pid>.json` recording session id `c1`
- **WHEN** the operator runs `tesseract restart sessions` from another pane
- **THEN** that pane SHALL run `claude --resume c1` in its current directory
