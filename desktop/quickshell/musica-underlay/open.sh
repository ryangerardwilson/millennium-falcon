#!/usr/bin/env bash
set -euo pipefail

config_dir="@HOME@/.config/quickshell/musica-underlay"

if quickshell ipc --path "$config_dir" call underlay ping >/dev/null 2>&1; then
  exit 0
fi

exec uwsm-app -- quickshell --no-duplicate --daemonize --path "$config_dir"
