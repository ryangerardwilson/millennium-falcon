# Change: Harden coding-skill compliance across Millennium Falcon

## Why

A full 11-section audit of the Millennium Falcon monorepo against the `coding` skill identified systemic gaps across performance budgets (`PF`), data modeling (`DM`), state ownership (`SO`), module boundaries (`BD`), data access (`DA`), the C-3PO OpenAPI contract (`AP`), type safety (`TY`), UI/UX (`UI`), test hygiene (`TS`), local development (`LD`), and specs/documentation (`DC`). Bringing the codebase into tight compliance makes every subsystem predictable, safe, and easy for future coding agents to grow without drift.

## What Changes

- **Specs & PF budgets (`PF-1`, `DC-2`)**: Document concrete latency/frame-time budgets in OpenSpec for `r3x` (20 FPS / `<= 50 ms`), `desktop/quickshell` (60 FPS / `<= 16.6 ms` on AC), and `k2so` shim dispatch (`< 25 ms` p95), and bring `bots/spec.md` up to date with the C-3PO v2 daily release-notes pipeline and OpenAPI 3.1 contract.
- **OpenAPI contract & layered `bots/c3po/site` (`AP-1..12`, `BD-5..8`, `DM-2..10`, `LD-4..11`)**: Complete `openapi/openapi.yaml` (including `GET /search.json`, `operationId`s, full request/response/error schemas, examples, `204` on `DELETE`), generate server and client contract code via `go generate`, layer `bots/c3po/site` into `domain`, `repo`, `httpapi`, and `seed`, and enforce conformance in tests and CI.
- **Unified pure-Go ORM (`DA-1..10`, `DM-2..13`, `SO-4..7`)**: Introduce `internal/core/orm` (GORM + pure-Go `modernc.org/sqlite` + versioned migrations) and migrate SQLite persistence off raw `/usr/bin/sqlite3` shelling and string-concatenated SQL while remaining backward-compatible with live operator databases.
- **State ownership, boundaries & types (`SO-1..10`, `BD-1..12`, `TY-1..16`)**: Stop `usage-limits.py` from mutating external CLI credential files, expose `mf config desks`, deduplicate `brokerwire`, tighten `architecture_test.go`, remove `player/` and empty legacy dirs, and harden enum/optional/union types.
- **UI/UX, tests & local dev (`UI-1..12`, `TS-1..18`, `LD-1..11`)**: Deduplicate QML widgets, add destructive-action confirmations, fix WCAG AA contrast/focus/reduced-motion on `ryangerardwilson.com`, remove `testing.Testing()` branches from production code where practical, and provide a one-command isolated local dev & synthetic seed/reset workflow.

## Impact

- Affected specs: `bots`, `musica`, `desktop`, `millennium-falcon`.
- Affected code: `openapi/`, `tools/oapigen/`, `bots/c3po/site/`, `internal/core/orm/`, `internal/core/config/`, `internal/bots/*`, `internal/cli/`, `internal/bootstrap/`, `internal/appdb/`, `internal/desktop/`, `internal/tool/`, `internal/snapshot/`, `internal/peer/`, `internal/slack/`, `desktop/quickshell/`, `desktop/omarchy/`, `scripts/`, `docs/`, `README.md`.
- Non-goals: Breaking existing live `~/.mf/` configs, live SQLite data, or live `ryangerardwilson.com` Postgres rows; all schema migrations remain backward-compatible.
