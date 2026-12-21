## ADDED Requirements

### Requirement: Tesseract owns the single Grok CLI launcher

When `~/.grok/bin/grok` exists, `tesseract tool apply [grok]`, `tesseract apply desktop`, and `install.sh` SHALL ensure `~/.local/bin/grok` is a symlink to `~/.grok/bin/grok` and SHALL write the Omarchy account dispatcher `~/.local/state/omarchy/agent-accounts/bin/grok` so it selects `GROK_HOME` via `omarchy-agent-account-home grok` when unset and directly executes `exec "$HOME/.grok/bin/grok" "$@"`. The dispatcher MUST NOT run `k2so grok`, `omarchy-agent-account-exec`, or `/usr/bin/grok`. When `~/.grok/bin/grok` does not exist, tesseract MUST leave both paths untouched and MUST NOT create broken symlinks or shims.

#### Scenario: Apply grok unifies bare grok to the Grok Build CLI

- **GIVEN** `~/.grok/bin/grok` exists and `~/.local/state/omarchy/agent-accounts/bin/grok` currently execs `k2so grok`
- **WHEN** `tesseract tool apply grok` or `tesseract apply desktop` runs
- **THEN** `~/.local/bin/grok` MUST symlink to `~/.grok/bin/grok`
- **AND** `~/.local/state/omarchy/agent-accounts/bin/grok` MUST select the Omarchy Grok account when `GROK_HOME` is unset and exec `~/.grok/bin/grok "$@"`
- **AND** `~/.local/state/omarchy/agent-accounts/bin/grok` MUST NOT invoke `k2so` or `/usr/bin/grok`

#### Scenario: Missing Grok Build binary writes no broken shim

- **GIVEN** `~/.grok/bin/grok` does not exist
- **WHEN** `tesseract tool apply grok` or `tesseract apply desktop` runs
- **THEN** tesseract MUST NOT create `~/.local/bin/grok` or `~/.local/state/omarchy/agent-accounts/bin/grok`
