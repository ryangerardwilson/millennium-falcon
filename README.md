# Millennium Falcon (`mf`)

**A bespoke Linux operating environment and Go monorepo built for shepherding coding agents—growing clean, durable software with specs, kernel sandboxes, and executable guardrails instead of churning code out of a factory.**

> Read daily engineering release notes automatically distilled from real commits in this workshop at **[ryangerardwilson.com](https://ryangerardwilson.com)**.

---

## Why This Exists

Most developer dotfiles are fragile piles of shell scripts, and most AI coding setups are loose prompts with zero structural memory or boundaries. As soon as multiple coding agents work on a real codebase concurrently, state duplicates, files overwrite each other, complexity creeps upward, and taste erodes.

**Millennium Falcon** (`mf`) solves that at the OS and tooling layer. Built as a clean personal overlay on top of vanilla [Omarchy](https://omarchy.org) (Arch + Hyprland), it unifies **~960 Go files and 370+ test suites** into a single compiled binary (`mf`) covering:

- **Kernel-confined agent execution** (Linux Landlock sandboxes + isolated git worktrees + cross-agent session forking)
- **AST-enforced editing boundaries** (SHA-256 optimistic file locking, symbol impact tracing, and automatic cyclomatic complexity gates)
- **Cross-agent shared memory** (transcript harvesting, periodic "dream" consolidation, stdio MCP server, and S3 backup)
- **Automated daily engineering publishing** (multi-account GitHub + OpenSpec diff harvesting, deterministic private-repo redaction, and a monochrome Three.js pixel-art website)
- **A custom Wayland/Quickshell visual OS layer** (4D tesseract animations, radial session & app launcher, live per-agent activity diamonds in the top bar, battery-aware power saving, and beat-reactive audio)
- **One-command fresh-machine bootstrap** (zero secret files in git, secret-scanned YAML configs synced to S3, credentials hydrated straight from 1Password)

---

## Architecture

One unidirectional Go monorepo. Every subsystem has an explicit dependency boundary enforced automatically by [`architecture_test.go`](architecture_test.go).

```mermaid
flowchart TD
    Base["Vanilla Omarchy Base (Arch + Hyprland + Quickshell)"]
    MF["Ship Core (mf CLI · Desktop · Tmux · Space · Power · Bootstrap)"]
    CP["Operator Cockpit (mf cockpit / mf cp)"]

    R2["R2-D2 · Tooling & AST Boundary"]
    K2["K-2SO · Landlock Security Harness"]
    L3["L3-37 · Cross-Agent Memory & MCP"]
    C3["C-3PO · Website & Daily Publisher"]
    R3["R3-X · Beat-Reactive DJ & Sync"]

    Cloud["Nebula Cloud (S3 Backups · Postgres · 1Password Crypt)"]

    Base --> MF
    MF --> CP
    MF --> R2
    MF --> K2
    MF --> L3
    MF --> C3
    MF --> R3
    K2 --> R2
    CP --> R2
    CP --> L3
    MF <--> Cloud
    L3 <--> Cloud
    C3 <--> Cloud
    R3 <--> Cloud
```

| Layer | Responsibility | Hard Boundary |
| :--- | :--- | :--- |
| **Ship Core (`mf`)** | Tmux session orchestration, Hyprland workspace navigator, Quickshell HUD/bar/screensaver, power management, config & bootstrap | Single binary entry (`cmd/mf`) |
| **Cockpit (`mf cp`)** | Keyboard-first operator TUI: tasks (`crusade`), persistent scheduler (`looptab`), system `health`, live S3-synced `docs`, `km` sticky-keys, `skills` | Never imports `c3po` or `k2so` |
| **R2-D2 (`mf r2d2`)** | AST boundary & complexity gate, Gmail (with standalone timer), Google Calendar, Slack, Cloudflare tunnels, 1Password bridge, notifications | Depends only on itself + `internal/core/*` |
| **K-2SO (`mf k2so`)** | Linux Landlock sandboxing, isolated git worktrees, shimmed tool broker, workspace trust, cross-agent `fork` across `agy`/`claude`/`codex`/`grok` | Brokers all confined agent execution |
| **L3-37 (`mf l337`)** | Cross-agent transcript harvester, background Markdown memory consolidation (`dream`), stdio MCP server, Nebula S3 sync | Zero coupling to other bots |
| **C-3PO (`mf c3po`)** | Powers `ryangerardwilson.com` (`bots/c3po/site/`) + 05:00 daily GitHub/OpenSpec release-notes pipeline with editable Markdown prompts | Self-contained web module + Go publisher |
| **R3-X (`mf r3x`)** | Radial cassette/song DJ (`musica`), YouTube audio import, beat-reactive background pulses, Nebula S3 library sync | Isolated player subsystem |

---

## Standout Engineering Features

### 1. AST & Complexity Guardrails for Coding Agents (`mf r2d2 ast`)
Agents do not get raw blind file overwrites in enforced repositories. A `PreToolUse` hook requires every edit to pass through `mf r2d2 ast`:
- **Optimistic hash locking (`--expect-hash`)**: Every read prints a `sha256`; every patch verifies it before writing, preventing stale-context overwrites when multiple agents work in parallel.
- **Symbol-level impact tracing**: `callers`, `callees`, `impact`, `map`, and `show` force agents to understand blast radius before editing.
- **Executable complexity ceiling**: Refuses Go, TypeScript, and Python patches that push any function to `max_cc` (default `30`) or above, and rejects unparsed Go syntax outright.

### 2. Linux Landlock Sandbox & Cross-Agent Forking (`mf k2so`)
- Runs **`agy`**, **`claude`**, **`codex`**, and **`grok`** inside isolated git worktrees restricted at the Linux kernel level via **Landlock**, with deterministic brokered writes and automatic workspace trust provisioning.
- Stamps every managed tmux pane with a peer identity so you can live-fork any running agent conversation into another pane—or even across different agent harnesses—with `mf fork <session> <pane> [agent]`.

### 3. Cross-Agent Shared Memory Over MCP (`mf l337`)
- Continuously harvests conversation transcripts across agents, consolidates durable facts and lessons into clean Markdown via periodic background `dream` passes, and exposes them to every agent over stdio MCP (`memory_search`, `memory_get`, `memory_remember`, `memory_forget`).
- Synced continuously to Nebula S3 (`s3://l337` + SQLite backup) and automatically hydrated during fresh-machine bootstrap.

### 4. Automated Daily Engineering Publisher (`mf c3po` & [ryangerardwilson.com](https://ryangerardwilson.com))
- Every morning at **05:00 IST** (`mf-c3po-releases.timer`), a configurable AI agent (`agy` by default; switchable to `claude`, `codex`, or `grok`) scans real commits pushed to `main` across personal and work GitHub accounts over the past 24 hours—pulling both bounded git diffs and touched OpenSpec design docs.
- **Prompt configurability over hardcoded prose**: Editorial voice, story-selection rubric, narrative structure, redaction policy, and examples live as plain editable Markdown files in `~/.mf/config/bots/c3po/editorial/` (backed up to S3).
- **Deterministic privacy boundary**: All private repositories are automatically abstracted to general architectural lessons; a deterministic redaction gate blocks any leaked private repo/org name or token pattern and triggers an auto-repair pass before refusing publication.
- **Zero-CMS Go website**: `bots/c3po/site/` serves a strict grayscale, terminal-typography site featuring a Bayer-dithered Three.js pixel-art spacecraft + 4D tesseract with scroll-driven camera choreography, a continuously animated Atari-style pixelated portrait, an interactive browser terminal, and jitter-free `rAF` `j`/`k` scrolling—all guarded by automated Go tests that reject non-grayscale colors or leaked internal jargon.

### 5. Tesseract Desktop Shell, Bar Telemetry & Power Awareness
- **Custom Quickshell + Hyprland layer**: 4D rotating tesseract animated background, screensaver, and workspace-switch transitions (`Super+Shift+H/L`), plus a unified tabbable radial HUD (`Super+T`, `Ctrl+H/L`) for tmux sessions and apps.
- **Live agent & background telemetry**: The top bar renders one spinning diamond per active agent, one waiting diamond per *actually finished* unseen agent (never inflating across idle panes), and live elapsed timers for background jobs (`[l337 dream:...]`, `[gmail clean:...]`, `[c3po release:...]`) with zero noisy toast spam.
- **Battery intelligence**: Animations automatically pause on battery (or manually via `mf powersaver on|off`), and a red-alert Hyprland shader activates automatically below 10% battery.
- **Live cloud-synced notes & zero-drama maintenance**: `mf cp docs` watches `:w` saves in real time and uploads straight to Nebula S3; `mf reboot` and `mf shutdown` checkpoint all tmux sessions and flush every tracked SQLite mirror before powering down.

---

## Executable Invariants

Taste decays across long agent sessions unless it is promoted from a chat reminder into code that fails `go test`:

| Check | What It Enforces |
| :--- | :--- |
| [`architecture_test.go`](architecture_test.go) | Every Go package in the monorepo may only import explicitly allowed module dependencies and third-party adapters. |
| [`internal/core/config`](internal/core/config/secrets.go) | Strict YAML decoding (`KnownFields(true)`) + automated secret scanner that blocks any API key, token, or private key inside `~/.mf/config/`. |
| [`internal/gitgate`](internal/gitgate) | Desktop theme and `keyd` sticky-keys applies are refused unless the working tree is a clean commit on `origin/main`. |
| [`bots/c3po/site/site_test.go`](bots/c3po/site/site_test.go) | Enforces 100% neutral grayscale (`R == G == B`), terminal-only fonts, Three.js Bayer pixel-art wiring, and plain-English public copy. |
| [`internal/quickshell/bar_activity_test.go`](internal/quickshell/bar_activity_test.go) | Executes the live QML JavaScript logic under Node.js to verify top-bar timers and exact unseen finished-agent counts. |
| [`desktop_privacy_test.go`](desktop_privacy_test.go) & [`screensaver_test.go`](screensaver_test.go) | Guards desktop state privacy, screensaver smoothness, and power-state transitions. |

---

## One-Command Fresh-Laptop Bootstrap

All secret-free configuration lives under `~/.mf/config/` and backs up atomically to Nebula S3 (`s3://backups/mf-config.tar.gz`). All credentials live in 1Password (`nebula crypt`). Zero secrets ever touch git, and zero post-bootstrap manual setup is required.

1. Install `nebula` and export your 1Password service-account token:
   ```sh
   export OP_SERVICE_ACCOUNT_TOKEN="..."
   ```
2. Clone and install Millennium Falcon:
   ```sh
   git clone https://github.com/ryangerardwilson/millennium-falcon ~/OpenSource/millennium-falcon
   cd ~/OpenSource/millennium-falcon && ./install.sh from "$PWD"
   ```

`install.sh` builds and installs `mf`, wires Hyprland/Quickshell/tmux/systemd user units (`mf-restore`, `mf-snapshot`, `mf-sleep-snapshot`, `mf-display`, `mf-looptab`, `mf-gmail.timer`, `mf-c3po-releases.timer`), and runs `mf bootstrap` to:
- Hydrate Vultr SSH keys, `wstunnel` proxy, `gh` auth, and local app secrets from 1Password (`nebula crypt Root`)
- Restore `~/.mf/config/` (including C-3PO editorial prompts) and `l337` memory from Nebula S3
- Sync curated agent skills into `~/.agents/skills/` and configure MCP + AST hooks

Run `mf bootstrap --push-secrets` anytime to refresh the encrypted secret bundle in 1Password, and `mf config backup` to snapshot `~/.mf/config/` to Nebula S3.

---

## CLI Quick Reference

Every subsystem runs cleanly through one unified CLI (`mf help [topic]`):

```sh
# Operator cockpit & ship controls
mf cockpit | mf cp [screen]           # Operator TUI (crusade, looptab, health, docs, km, skills, ...)
mf open picker | browser | space      # Radial HUD, terminal session browser, Hyprland navigator
mf powersaver on | off | status       # Toggle desktop/screensaver animations immediately
mf fork <session> <pane> [agent]      # Fork a running agent pane into another pane or harness
mf config status | validate | backup  # Validate secret-free YAML configs and back up to S3
mf bootstrap [--quiet|--push-secrets] # Full idempotent machine setup

# Shipboard bots
mf r2d2 <ast|gmail|gcal|slack|pass|tunnel|dirt|mess|notify|...>
mf k2so <agy|claude|codex|grok|fork|harness>
mf c3po [release run [--dry-run] | release timer status | editorial edit]
mf l337 <mcp|harvest|dream|sync|search|remember|forget|status>
mf r3x  [open|play|serve|reload|config]
```

---

## Deep-Dive Documentation

- [Documentation Index](docs/index.md) — entry point for contributors and operators
- [Architecture](docs/architecture.md) — subsystem boundaries, state ownership, and data flow
- [Local Development](docs/local-development.md) — running tests (`GOWORK=off go test ./...`) and working inside the AST boundary
- [Deployment](docs/deployment.md) & [Operations](docs/operations.md) — `install.sh`, systemd timers, and Nebula deployments
- [OpenSpec Specifications](openspec/specs/) — design intent and behavioral specs
