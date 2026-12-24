# Design: Zero-Post-Bootstrap Credential Loading via Nebula Crypt

## Single Seed Credential

On a brand-new laptop, the sole manual credential is the **1Password Service Account Auth Token** (passed via `OP_SERVICE_ACCOUNT_TOKEN` or saved to `~/.config/c3po/pass/service-account-token`). Because `nebula crypt` invokes `op` directly against 1Password, it works before SSH to `del-vc2` is configured.

## Bootstrap Order

1. **Ensure base dirs:** `~/.mf/secrets` (`0700`) and `~/.mf/state` (`0755`).
2. **Persist 1Password token:** Mirror between `OP_SERVICE_ACCOUNT_TOKEN`, `~/.mf/secrets/r2d2/pass/service-account-token`, and `~/.config/c3po/pass/service-account-token` (`0600`) so `nebula crypt` and `mf r2d2 pass` work permanently.
3. **Load credentials from `nebula crypt Root`** (idempotent — skips files/auth already present; skips gracefully with warning when `nebula` or the 1Password token is absent):
   - `VULTR_DEL_VC2_KEY` → `~/.ssh/keys/vultr-del-vc2` (`0600`)
   - `VULTR_DEL_VC2_PUB` → `~/.ssh/keys/vultr-del-vc2.pub` (`0644`)
   - `NEBULA_SSH_PROXY_TOKEN` → `~/.ssh/del-vc2-proxy` (`0700`) + `Host del-vc2` block in `~/.ssh/config` (`0600`)
   - `GH_PERSONAL_PAT` → piped on stdin to `gh auth login --with-token` + `gh auth setup-git` when `gh auth status` is unauthenticated
   - `MF_SECRETS_BUNDLE` → base64-decoded tar.gz extracted to `~/.mf/secrets/r2d2/` (`0600`) and mirrored to `~/.config/c3po/{gmail/credentials,gcal/credentials,slack}` and `~/.local/share/c3po/{gmail/tokens,gcal/tokens}` (`0600`) when missing
4. **Restore `~/.mf/config/`** from Nebula S3 (`s3://backups/mf-config.tar.gz`) when `ship.yaml` is missing (now that `del-vc2` SSH is configured).
5. **Ensure Cockpit Looptab** link + schedule render.
6. **Sync public & private skills** into `~/.agents/skills/`.
7. **Wire agent harnesses** (MCP, PreToolUse AST hooks, `~/.agents/AGENTS.md`).

## Secret Safety

- All secrets are passed via stdin or written directly to mode-`0700` directories / mode-`0600` files, never passed on command-line argv, never written to `~/.mf/config/`, and never printed to stdout or stderr.
- Tar extraction enforces clean relative paths (rejecting `..`, absolute paths, or non-regular files).
- `mf bootstrap --push-secrets` updates `MF_SECRETS_BUNDLE` in `nebula crypt Root` directly via `nebula crypt Root --create|--edit` over stdin.
