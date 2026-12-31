#!/usr/bin/env bash
# scripts/dev.sh — One-command isolated local development environment (LD-1).
# Never touches ~/.mf, live Nebula S3, or production PostgreSQL/origin.
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DEV_DIR="${MF_DEV_DIR:-$ROOT_DIR/.dev}"
export MF_ROOT="$DEV_DIR/mf"
export MF_LOCAL_S3_DIR="$DEV_DIR/s3"
export GOCACHE="${GOCACHE:-$(go env GOCACHE)}"
export GOMODCACHE="${GOMODCACHE:-$(go env GOMODCACHE)}"
export GOPATH="${GOPATH:-$(go env GOPATH)}"
export MISE_CONFIG_DIR="${MISE_CONFIG_DIR:-$HOME/.config/mise}"
export MISE_DATA_DIR="${MISE_DATA_DIR:-$HOME/.local/share/mise}"
export XDG_CONFIG_HOME="$DEV_DIR/xdg-config"
export XDG_STATE_HOME="$DEV_DIR/xdg-state"
export XDG_CACHE_HOME="$DEV_DIR/xdg-cache"
export APP_ENV="local"
export PORT="${PORT:-8080}"
export ORIGIN="http://127.0.0.1:${PORT}"

mkdir -p "$MF_ROOT/config/bots" "$MF_LOCAL_S3_DIR" "$XDG_CONFIG_HOME" "$XDG_STATE_HOME" "$XDG_CACHE_HOME"

# Copy local-safe example configs into the isolated MF_ROOT on first run.
if [[ ! -f "$MF_ROOT/config/ship.yaml" ]]; then
  cp "$ROOT_DIR/config/examples/ship.yaml" "$MF_ROOT/config/ship.yaml"
fi
for bot in r2d2 k2so c3po r3x l337; do
  dst="$MF_ROOT/config/bots/$bot/config.yaml"
  if [[ ! -f "$dst" && -f "$ROOT_DIR/config/examples/bots/$bot/config.yaml" ]]; then
    mkdir -p "$(dirname "$dst")"
    cp "$ROOT_DIR/config/examples/bots/$bot/config.yaml" "$dst"
  fi
done

echo "mf-dev: MF_ROOT=$MF_ROOT"
echo "mf-dev: MF_LOCAL_S3_DIR=$MF_LOCAL_S3_DIR"
(cd "$ROOT_DIR" && GOWORK=off go run ./cmd/mf config validate)

if [[ "${1:-}" == "--config-only" ]]; then
  echo "mf-dev: isolated config validated; exiting (--config-only)."
  exit 0
fi

# Start or connect to a local PostgreSQL database for bots/c3po/site.
DB_URL="${DATABASE_URL:-}"
if [[ -z "$DB_URL" ]]; then
  if command -v psql >/dev/null 2>&1 && pg_isready -q 2>/dev/null; then
    createdb rgw_local 2>/dev/null || true
    DB_URL="postgres:///rgw_local?host=/run/postgresql&sslmode=disable"
  elif command -v docker >/dev/null 2>&1; then
    if ! docker ps --format '{{.Names}}' | grep -qx 'mf-dev-postgres'; then
      docker rm -f mf-dev-postgres >/dev/null 2>&1 || true
      docker run -d --name mf-dev-postgres \
        -e POSTGRES_USER=mf \
        -e POSTGRES_PASSWORD=mf \
        -e POSTGRES_DB=rgw_local \
        -p 127.0.0.1:54329:5432 \
        postgres:16-alpine >/dev/null
      echo "mf-dev: waiting for local docker postgres on 127.0.0.1:54329..."
      for _ in $(seq 1 30); do
        docker exec mf-dev-postgres pg_isready -U mf -d rgw_local >/dev/null 2>&1 && break
        sleep 1
      done
    fi
    DB_URL="postgres://mf:mf@127.0.0.1:54329/rgw_local?sslmode=disable"
  else
    echo "mf-dev: neither a running local PostgreSQL nor docker is available." >&2
    echo "mf-dev: start PostgreSQL or pass DATABASE_URL=postgres://127.0.0.1:5432/rgw_local?sslmode=disable" >&2
    exit 1
  fi
fi

export DATABASE_URL="$DB_URL"
echo "mf-dev: seeding local C-3PO site database..."
(cd "$ROOT_DIR/bots/c3po/site" && GOWORK=off go run . seed)

echo "mf-dev: serving C-3PO site at $ORIGIN"
echo "mf-dev: local synthetic API token: rgw_local_dev_00000000000000000000000000000000"
exec bash -c "cd '$ROOT_DIR/bots/c3po/site' && exec env GOWORK=off go run . serve"
