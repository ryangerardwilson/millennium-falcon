# Adopt Millennium Falcon Monorepo

## Why

Personal desktop customizations, agent tooling (`c3po`), operator TUI (`r2d2`), security harness (`k2so`), goal/outcome tracker (`crusade`), music player (`musica`), and personal website (`Apps/ryangerardwilson`) are spread across five separate repositories and multiple configuration trees (`~/.config/c3po`, `~/.config/crusade`, `~/.tesseract`, `~/.local/share/r2d2`, `~/.local/state/k2so`). Consolidating them into a single monorepo above vanilla Omarchy with one CLI (`mf`) and one root (`~/.mf/`) eliminates config splatter, simplifies AI engineering across boundaries, and removes the need for the legacy home-directory `templar_desktop` repository.

## What Changes

- **BREAKING:** Rename repository and module `github.com/ryangerardwilson/tesseract` to `github.com/ryangerardwilson/millennium-falcon`, with single installed binary `mf` on `PATH` (strictly `mf` subcommands; no standalone bot shims).
- **BREAKING:** Consolidate all ship and bot configuration under `~/.mf/config/` (`ship.yaml` and `bots/<bot>/config.yaml`), with local-only secrets under `~/.mf/secrets/` (or fetched via `nebula crypt`) and ephemeral runtime state under `~/.mf/state/`.
- Add `mf config migrate`, `mf config backup`, and `mf config restore` to migrate legacy configs into `~/.mf/config/` and back up secret-free YAML to Nebula S3.
- Reorganize subsystems into one ship core, one special Cockpit entity, and four bots:
  - **Ship core** (`mf <ship-cmd>`): Omarchy desktop/hypr/quickshell/theme/chrome/tmux/display/clean/reboot/sleepwatch/slack-bar and `km` (keyd sticky keys, non-droid).
  - **Cockpit** (`mf cockpit [screen]`): operator TUI absorbing former `r2d2` (excluding `web`), former `crusade` (including `nlp`), and interactive `km` configuration.
  - **R2-D2 bot** (`mf r2d2 <tool>`): former `c3po` tooling CLI (`ast`, `clippy`, `deport`, `dirt`, `gcal`, `gmail`, `idealake`, `looptab`, `mess`, `notify`, `o`, `l`, `cyclotree`, `pass`, `skills`, `slack`, `tunnel`, `xl`).
  - **K-2SO bot** (`mf k2so <cmd>`): former `k2so` security harness and broker.
  - **C-3PO bot** (`mf c3po <cmd>`): personal website droid owning both `bots/c3po/site/` (formerly `Apps/ryangerardwilson`) and website copy/content management (formerly `r2d2/internal/web`), governed by `openapi/c3po.yaml`.
  - **R-3X bot** (`mf r3x <cmd>`): former `musica` DJ player, audio daemon, YouTube downloader, and Nebula S3 music sync.

## Capabilities

### New Capabilities
- `millennium-falcon`: Single `mf` CLI, `~/.mf/` root layout, typed YAML config loader/migrator, Nebula S3 config backup/restore, and enforced module dependency boundaries.
- `cockpit`: Operator TUI inside `mf cockpit` combining former `r2d2` screens (without website copy management), absorbed `crusade` modes, and `km` keyd configuration.
- `bots`: Four shipboard bots (`r2d2`, `k2so`, `c3po`, `r3x`) under `mf <bot>`, each with typed `~/.mf/config/bots/<bot>/config.yaml` and strict package boundaries.

### Modified Capabilities
- `tesseract`, `musica`, `desktop`, `agent-tools`: Exposed under `mf` (`mf r3x` for music) reading `~/.mf/` while preserving Omarchy integration, `nebula keep` SQLite durability, and performance budgets.

## Non-Goals
- Modifying upstream Omarchy files under `/usr/share/omarchy` or `~/.local/share/omarchy`.
- Absorbing `nebula`, `l337`, `genesys`, or `skills` into this repository.
- Storing plaintext secrets in git, docs, or `config.yaml`.
