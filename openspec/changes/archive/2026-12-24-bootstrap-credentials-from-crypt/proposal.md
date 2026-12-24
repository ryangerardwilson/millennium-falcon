# Change: Load All Workstation Credentials from Nebula Crypt During Bootstrap

## Why

Previously, bootstrapping a fresh laptop still left manual post-bootstrap credential steps: placing the Vultr SSH key and `wstunnel` proxy script before `nebula s3` worked, authenticating `gh`, and re-authorizing local Gmail/GCal/Slack OAuth tokens. Because `nebula crypt` talks directly to 1Password using only the 1Password Service Account Auth Token, `mf bootstrap` can load every other credential automatically from `nebula crypt Root` so there is no post-bootstrap step.

## What Changes

- Extend `internal/bootstrap` (`mf bootstrap`) to run a `nebula crypt Root` credential phase **before** Nebula S3 config restore:
  1. Persist the 1Password service account token (from `OP_SERVICE_ACCOUNT_TOKEN` or whichever of `~/.mf/secrets/r2d2/pass/service-account-token` / `~/.config/c3po/pass/service-account-token` already exists) to both mode-`0600` locations when missing.
  2. Materialize `~/.ssh/keys/vultr-del-vc2` (`0600`), `~/.ssh/keys/vultr-del-vc2.pub` (`0644`), `~/.ssh/del-vc2-proxy` (`0700`), and the `Host del-vc2` entry in `~/.ssh/config` (`0600`) from `VULTR_DEL_VC2_KEY`, `VULTR_DEL_VC2_PUB`, and `NEBULA_SSH_PROXY_TOKEN` when missing.
  3. Authenticate `gh` (`gh auth login --with-token` + `gh auth setup-git`) from `GH_PERSONAL_PAT` via stdin when `gh` is installed and not yet authenticated.
  4. Restore `~/.mf/secrets/r2d2/{gcal,gmail,slack}` (mode `0600`) and mirror the runtime `c3po` secret paths from `MF_SECRETS_BUNDLE` (base64-encoded tar.gz stored in `nebula crypt Root`) when missing.
- Add `mf bootstrap --push-secrets` to pack `~/.mf/secrets/r2d2/{gcal,gmail,slack}` into `MF_SECRETS_BUNDLE` (creating or updating the item in `nebula crypt Root`) without ever printing secret bytes.
- Never log, print, or store any secret inside `~/.mf/config/`, S3, git, or command arguments.

## Impact

- Affected specs: `millennium-falcon`.
- Affected code: `internal/bootstrap/`, `README.md`, `docs/local-development.md`.
