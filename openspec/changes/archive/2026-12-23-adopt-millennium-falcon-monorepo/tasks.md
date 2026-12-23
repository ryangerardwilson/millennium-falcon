# Tasks: Adopt Millennium Falcon Monorepo

## Phase 0 — OpenSpec & Repo Setup
- [x] Rename GitHub repository `ryangerardwilson/tesseract` to `ryangerardwilson/millennium-falcon` and update `origin` remote.
- [x] Record baseline `c3po ast hook` latency measurement (5.5ms p50 / 5.9ms p95).
- [ ] Validate OpenSpec change `adopt-millennium-falcon-monorepo` with `--strict --no-interactive`.

## Phase 1 — Core Layer, Unified YAML Config, R-3X Extraction & `mf` CLI
- [ ] Update `go.mod` module path to `github.com/ryangerardwilson/millennium-falcon` and add `gopkg.in/yaml.v3`.
- [ ] Implement `internal/core/paths`, `internal/core/config`, `internal/core/brokerwire`, and `internal/core/version` (bump to `9.0.0`).
- [ ] Implement `mf config migrate`, `mf config backup`, `mf config restore`, and committed example configs under `config/examples/`.
- [ ] Move `internal/musica/*` to `internal/bots/r3x/*` and add `cmd/mf` dispatcher.

## Phase 2 — Onboard R2-D2 & K-2SO Bots
- [ ] Import `OpenSource/c3po` packages into `internal/bots/r2d2/*` wired to `~/.mf/config/bots/r2d2/config.yaml` and `~/.mf/secrets/`.
- [ ] Import `OpenSource/k2so` packages into `internal/bots/k2so/*` wired to `~/.mf/config/bots/k2so/config.yaml` and `~/.mf/state/k2so/`, dispatching `mf r2d2` / `mf`.
- [ ] Update `architecture_test.go` and verify `GOWORK=off go test ./...` and `< 15 ms` p95 for `mf r2d2 ast hook`.

## Phase 3 — Onboard C-3PO Website Bot & Cockpit (with Crusade & km)
- [ ] Move `Apps/ryangerardwilson` to `bots/c3po/site/` and `OpenSource/r2d2/internal/web` to `internal/bots/c3po/` with `openapi/c3po.yaml` + contract test.
- [ ] Import `OpenSource/r2d2` (minus `web`) and `OpenSource/crusade` into `internal/cockpit/*`, plus Cockpit's interactive `km` config screen.
- [ ] Enforce all module boundaries in `architecture_test.go` and pass full test suites (`mf` + `bots/c3po/site`).

## Phase 4 — Atomic Live Cutover & Install
- [ ] Update `install.sh`, desktop/hypr/quickshell/tmux scripts, and systemd units for `mf`, `~/.mf`, and `r3x`.
- [ ] Commit, push to `origin/main`, run `mf config migrate` + `mf config backup`, and install via `./install.sh from "$PWD"`.
- [ ] Atomically switch live agent hooks, systemd user units, `looptab`, `genesys/provision.py`, skills (`cockpit-skills`), and `~/.agents/AGENTS.md` to `mf`.

## Phase 5 — Live Verification, Docs, Archive & Retirement
- [ ] Run end-to-end live verification across `mf`, `cockpit`, `r2d2`, `k2so`, `c3po`, `r3x`, and `nebula keep status` (adopt `l337.sqlite`).
- [ ] Archive OpenSpec change and update `README.md` + `docs/{index,local-development,architecture,deployment,operations}.md`.
- [ ] Archive legacy GitHub repos (`c3po`, `r2d2`, `k2so`, `crusade`, `templar_desktop`) read-only and retire legacy local paths.
