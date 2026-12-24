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

## Running the C-3PO Site Locally

```sh
cd bots/c3po/site
cp config.env.example config.env
GOWORK=off go run .
```

Point `DATABASE_URL` in `config.env` only at a local database; the server migrates and seeds on startup.
