# Design: Coding-Skill Compliance Overhaul

## Key Architectural Decisions

1. **Single Pure-Go ORM (`internal/core/orm`)**
   - `bots/c3po/site` already uses `gorm.io/gorm` on PostgreSQL; the root module already depends on pure-Go `modernc.org/sqlite`.
   - Adding a lightweight `internal/core/orm` package wrapping `gorm.io/gorm` with a pure-Go `modernc.org/sqlite` dialector preserves `CGO_ENABLED=0` static builds, enforces `PRAGMA foreign_keys = ON`, `busy_timeout = 5000`, and `journal_mode = WAL`, provides a versioned `schema_migrations` ledger, and eliminates all string-concatenated SQL (`DA-2`/`DA-3`) in favor of typed GORM `clause` builders.
   - Backward compatibility: migrations use additive, idempotent steps so live operator databases under `~/.sqlx/data/` or `~/.mf/` upgrade transparently without data loss.

2. **Zero-External-Binary OpenAPI Codegen (`tools/oapigen`)**
   - `go generate` is an approved generator under `mf r2d2 ast`.
   - `tools/oapigen` parses and validates `openapi/openapi.yaml` and emits:
     - `bots/c3po/site/internal/contract/contract_gen.go` (DTOs, request/response validators, route table, JSON error helpers)
     - `internal/bots/c3po/contract_gen.go` (typed HTTP client & DTOs reused by `internal/bots/c3po/release`)
   - Automated tests in both modules fail if generated code drifts from `openapi/openapi.yaml` or if any served HTTP handler deviates from the contract.

3. **Layered `bots/c3po/site`**
   - Split `bots/c3po/site` into `internal/domain` (pure types + clock-injected normalization + domain errors), `internal/repo` (GORM typed queries + versioned migrations + transactions), `internal/httpapi` (thin HTTP handlers + OpenAPI validation + uniform JSON errors), and `internal/seed` (deterministic synthetic seed & reset gated to local/test environments).

4. **Strict Documentation & README Hygiene**
   - `README.md` stays crisp and within 2 screens with strictly the 4 `DC-7` sections (opening sentence, Quick start, Usage, link to `docs/index.md`); architecture diagrams, performance budgets, data model, state ownership, and boundaries live in `docs/architecture.md`; host rollback lives in `docs/operations.md`.
   - `AGENTS.md` documents its `DC-6` tool-required exception explicitly (required at repo root by OpenSpec and coding-agent harnesses).
