# Local Development

Setup, building, configuration, and testing for engineers and agents working on `millennium-falcon`.

## Prerequisites

- Go `1.27+` (`go version`)
- `npm` (for OpenSpec validation: `npm exec -- openspec validate --all --strict --no-interactive`)
- Optional for `bots/c3po/site`: local PostgreSQL database (`createdb rgw_local`)

## Running Tests

Run tests with `GOWORK=off` so the home workspace `go.work` does not interfere:

```sh
GOWORK=off go test ./...
(cd bots/c3po/site && GOWORK=off go test ./...)
```

Every test uses isolated temp directories (`t.TempDir()`, `MF_ROOT`, `SQLX_ROOT`, `XDG_CONFIG_HOME`) and never touches live workstation state or production services.

## Local Configuration

Committed secret-free YAML examples live under `config/examples/`:

- `config/examples/ship.yaml`
- `config/examples/bots/r2d2/config.yaml`
- `config/examples/bots/k2so/config.yaml`
- `config/examples/bots/c3po/config.yaml`
- `config/examples/bots/r3x/config.yaml`
- `config/examples/bots/l337/config.yaml`

Point `MF_ROOT` at a temporary directory to run `mf config validate`, `mf config status`, `mf config migrate`, or `mf bootstrap --skip-crypt --skip-restore --skip-skills` without touching `~/.mf`.

## One-Command Local Development

Start an isolated local workstation config (`MF_ROOT=.dev/mf`), filesystem S3 substitute (`MF_LOCAL_S3_DIR=.dev/s3`), local PostgreSQL database, deterministic synthetic seed, and the C-3PO site server:

```sh
bash scripts/dev.sh
```

Validate the isolated local config without starting Postgres:

```sh
bash scripts/dev.sh --config-only
```

## Seeding and Resetting the Local C-3PO Site

The C-3PO site binary exposes explicit `migrate`, `seed`, `reset`, and `serve` subcommands. `seed` and `reset` refuse non-local `DATABASE_URL`, non-local `ORIGIN`, or `APP_ENV=production`.

```sh
cd bots/c3po/site
cp config.env.example config.env
GOWORK=off go run . seed    # idempotent synthetic local dataset
GOWORK=off go run . serve   # serves http://127.0.0.1:8080
GOWORK=off go run . reset   # wipes local rows and re-seeds cleanly
```

The local seed provisions a deterministic synthetic API key for curl/TUI testing against `http://127.0.0.1:8080`:

```sh
export C3PO_TOKEN=rgw_local_dev_00000000000000000000000000000000
curl -H "Authorization: Bearer $C3PO_TOKEN" http://127.0.0.1:8080/api/v1/releases
```

## Local S3 Substitute

Set `MF_LOCAL_S3_DIR=/tmp/mf-s3` to route `mf config backup` and `mf config restore` to a local filesystem directory instead of Nebula S3.
