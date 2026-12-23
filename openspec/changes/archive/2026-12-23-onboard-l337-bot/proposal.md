# Onboard L337 as a Millennium Falcon Bot

## Why

`l337` (the shared cross-agent memory engine and MCP server) is currently a separate repository and standalone binary on `PATH`, while the other personal droids (`r2d2`, `k2so`, `c3po`, `r3x`) already live inside `millennium-falcon` (`mf`) under `~/.mf/config/bots/<bot>/config.yaml`. Absorbing `l337` into `millennium-falcon` completes the shipboard bot roster, removes the external `github.com/ryangerardwilson/l337` Go module dependency from Cockpit, and unifies its configuration under `~/.mf/config/bots/l337/config.yaml`.

## What Changes

- Add `l337` (`paths.BotL337`) as a shipboard bot dispatched via `mf l337 <command>` (including `mf l337 mcp`, `mf l337 harvest`, `mf l337 dream`, `mf l337 sync`, `mf l337 search`, `mf l337 remember`, `mf l337 status`).
- Store L337 configuration in `~/.mf/config/bots/l337/config.yaml` (`core/config.L337Config`), supported by `mf config status|validate|migrate|backup|restore|path l337`.
- Import `l337`'s memory engine and MCP server into `internal/bots/l337/` and rewire `internal/cockpit/l337screen` to call `internal/bots/l337/memory` in process.
- Update live MCP configs (Antigravity, Claude Code, Codex, Grok), `looptab`, `genesys/provision.py`, and `root` skill to invoke `mf l337 ...`, and archive the standalone `ryangerardwilson/l337` repository.

## Capabilities

### Modified Capabilities
- `bots`: Expand shipboard bots to five (`r2d2`, `k2so`, `c3po`, `r3x`, `l337`), each configured via `~/.mf/config/bots/<bot>/config.yaml`.

## Non-Goals
- Changing the `s3://l337` Nebula bucket format or `l337.sqlite` schema.
