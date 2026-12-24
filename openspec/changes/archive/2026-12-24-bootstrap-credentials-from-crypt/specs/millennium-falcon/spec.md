## MODIFIED Requirements

### Requirement: Fresh-laptop bootstrap after Nebula installation
Once `nebula` is installed and the 1Password service account token (`OP_SERVICE_ACCOUNT_TOKEN` or token file) is present, installing `mf` MUST bring the workstation to a complete ready state via `mf bootstrap` with no post-bootstrap credential steps: loading the Vultr SSH key, `wstunnel` proxy, `gh` authentication, and `~/.mf/secrets/` (`gmail`, `gcal`, `slack`) from `nebula crypt Root`, restoring `~/.mf/config/` from Nebula S3 when absent, syncing public and private skills into `~/.agents/skills/`, configuring agent MCP and PreToolUse AST hooks, and installing `mf-looptab.service`.

#### Scenario: Fresh machine install restores config and skills
- **WHEN** `mf bootstrap` runs on a machine with `nebula` and the 1Password service account token configured and no existing `~/.ssh/keys/vultr-del-vc2`, `~/.mf/secrets/r2d2/gmail`, or `~/.mf/config/ship.yaml`
- **THEN** `mf` persists the 1Password token (`0600`), materializes SSH (`vultr-del-vc2`, `del-vc2-proxy`, `Host del-vc2` in `~/.ssh/config`), authenticates `gh` via stdin, restores `~/.mf/secrets/` from `MF_SECRETS_BUNDLE`, restores `~/.mf/config/` from `s3://backups/mf-config.tar.gz`, syncs public and private skills into `~/.agents/skills/`, and writes `mf l337 mcp` and `mf r2d2 ast hook` wiring without printing any secret value.

#### Scenario: Existing machine install preserves local config
- **WHEN** `mf bootstrap` runs on a machine that already has `~/.ssh/keys/vultr-del-vc2`, `~/.mf/secrets/`, and `~/.mf/config/ship.yaml`
- **THEN** `mf` leaves existing local config and credentials intact while idempotently ensuring harness wiring and skills stay synchronized.
