# bots Specification

## Purpose
TBD - created by archiving change adopt-millennium-falcon-monorepo. Update Purpose after archive.
## Requirements
### Requirement: Four named bots with isolated config
The system MUST provide four shipboard bots under `mf`: `r2d2` (tooling), `k2so` (security harness), `c3po` (personal website), and `r3x` (DJ / music player), each configured via `~/.mf/config/bots/<bot>/config.yaml`.

#### Scenario: R2-D2 tooling commands
- **WHEN** an agent or user runs `mf r2d2 <tool>` (such as `ast`, `gmail`, `gcal`, `slack`, `looptab`, `skills`, `notify`, `pass`, `tunnel`, `clippy`, `dirt`, `deport`, `idealake`, `mess`)
- **THEN** `r2d2` reads its configuration from `~/.mf/config/bots/r2d2/config.yaml`, secrets from `~/.mf/secrets/` or `nebula crypt`, and executes without opening a TUI.

#### Scenario: K-2SO security harness
- **WHEN** the operator runs `mf k2so ...`
- **THEN** `k2so` enforces session confinement, worktree isolation, workspace trust, and brokered `aws`/`gh`/`gmail`/`mf` commands using `~/.mf/config/bots/k2so/config.yaml` and `~/.mf/state/k2so/`.

#### Scenario: C-3PO website ownership and copy management
- **WHEN** the operator runs `mf c3po`
- **THEN** `c3po` opens the `ryangerardwilson.com` copy management TUI (reading `RGW_API_KEY` via `nebula crypt` and settings from `~/.mf/config/bots/c3po/config.yaml`), and the site source lives in `bots/c3po/site/` conforming to `openapi/c3po.yaml`.

#### Scenario: R-3X DJ player
- **WHEN** the operator runs `mf r3x ...` or opens the R-3X tab in the `Super+T` launcher
- **THEN** `r3x` manages playback, cassette radials, YouTube downloads, and Nebula S3 music sync using `~/.mf/config/bots/r3x/config.yaml` and `musica.sqlite`.

