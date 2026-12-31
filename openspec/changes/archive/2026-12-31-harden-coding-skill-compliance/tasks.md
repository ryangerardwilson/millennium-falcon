## 1. Specs, Docs, PF Baselines & AST Gap

- [x] 1.1 Archive the 5 completed legacy OpenSpec changes and validate `harden-coding-skill-compliance` with `--strict --no-interactive`
- [x] 1.2 Align `README.md`, `AGENTS.md`, `docs/architecture.md`, `docs/deployment.md`, and `docs/operations.md` with `DC-1..18`
- [x] 1.3 Add `PF-2` declarations, repeatable `Benchmark*` tests (`PF-6`), and `r2d2 ast hook` fast-path dispatch (`PF-7`)
- [x] 1.4 Reduce `mf r2d2 ast gap` to `over 0`

## 2. OpenAPI Contract, Codegen & Layered `bots/c3po/site`

- [x] 2.1 Complete `openapi/openapi.yaml` (`GET /search.json`, `operationId`s, parameters, request/response/error schemas, examples, `204` on `DELETE`)
- [x] 2.2 Add `tools/oapigen` (`go generate`) emitting `bots/c3po/site/internal/contract` and `internal/bots/c3po/contract_gen.go`
- [x] 2.3 Split `bots/c3po/site` into `domain`, `repo`, `httpapi`, and `seed` with OpenAPI validation middleware, boundary test, and `api_test.go`
- [x] 2.4 Add `bots/c3po/site` tests and OpenAPI conformance check to `.github/workflows/release.yml`

## 3. Unified Pure-Go ORM & Data Access Hardening

- [x] 3.1 Add `internal/core/orm` (GORM + pure-Go `modernc.org/sqlite` + versioned `schema_migrations` ledger)
- [x] 3.2 Migrate `r3x/store`, `l337/memory`, `appdb`/`desktop`/`tool`/`snapshot`/`peer`/`slack`, `r2d2/idealake`/`tuisession`/`sqlxdb`/`cachedb`, `k2so`, `looptab`, and `crusade` off string-built SQL onto `internal/core/orm`
- [x] 3.3 Fix `l337` multi-store sync/outbox/idempotency (`SO-4`, `SO-6`, `SO-7`) and `k2so` single-tx `Broker.open` (`SO-6`)

## 4. State Ownership, Boundaries & Type System

- [x] 4.1 Stop `usage-limits.py` from writing external CLI credential files (`SO-1`), expose `mf config desks` for launcher scripts (`SO-3`), and align `r2d2/{gmail,slack}` paths (`SO-1`)
- [x] 4.2 Move `NebulaS3`/CLI out of `internal/core/config` (`BD-2`), remove `player/` & empty legacy dirs (`BD-10`), deduplicate `brokerwire` (`TY-1`), and tighten `architecture_test.go` (`BD-12`)
- [x] 4.3 Harden closed enums, tagged unions/constructors, explicit optionality, and typed boundary parsing (`TY-2..7`, `SO-10`)

## 5. UI/UX, Test Hygiene & Local Development

- [x] 5.1 Deduplicate QML desk/chrome components (`UI-2`), add shared QML/CSS tokens (`UI-1`), fix WCAG AA contrast/focus/ARIA/reduced-motion (`UI-8..12`), add confirmations on destructive actions (`UI-6`), and add loading/busy/plain-error UX (`UI-4`, `UI-5`, `UI-7`)
- [x] 5.2 Remove `SetRunAppForTest` and `testing.Testing()` production branches (`TS-8`), isolate host/sleep/clock tests (`TS-2`, `TS-3`), and clean up `TS-18`
- [x] 5.3 Add `scripts/dev.sh` (`LD-1`), local non-test fakes (`LD-2`), local-safe `config/examples/` (`LD-3`), deterministic guarded `seed`/`reset` (`LD-4..11`), and update `docs/local-development.md`

## 6. Verification & Archive

- [x] 6.1 Run `GOWORK=off go test ./...`, `(cd bots/c3po/site && GOWORK=off go test ./...)`, `go vet ./...`, `mf r2d2 ast gap`, and PF benchmarks
- [x] 6.2 Re-audit compliance and archive `harden-coding-skill-compliance`
