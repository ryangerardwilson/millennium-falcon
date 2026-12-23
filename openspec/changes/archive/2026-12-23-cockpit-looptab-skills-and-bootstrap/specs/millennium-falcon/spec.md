## ADDED Requirements

### Requirement: Fresh-laptop bootstrap after Nebula installation
Once `nebula` is installed and the Vultr SSH key is configured, installing `mf` MUST bring the workstation to a ready state via `mf bootstrap` without requiring `genesys`: restoring `~/.mf/config/` from Nebula S3 when absent, syncing public and private skills into `~/.agents/skills/`, configuring agent MCP and PreToolUse AST hooks, and installing `mf-looptab.service`.

#### Scenario: Fresh machine install restores config and skills
- **WHEN** `mf bootstrap` runs on a machine with `nebula` configured and no existing `~/.mf/config/ship.yaml`
- **THEN** `mf` restores `~/.mf/config/` from `s3://backups/mf-config.tar.gz`, syncs public and private skills into `~/.agents/skills/`, and writes `mf l337 mcp` and `mf r2d2 ast hook` wiring for supported agent harnesses.

#### Scenario: Existing machine install preserves local config
- **WHEN** `mf bootstrap` runs on a machine that already has `~/.mf/config/ship.yaml`
- **THEN** `mf` leaves local `~/.mf/config/` intact while idempotently ensuring harness wiring and skills stay synchronized.
