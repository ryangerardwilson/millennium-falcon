#!/usr/bin/env bash
set -euo pipefail

config_dir="@HOME@/.config/quickshell/widget-chrome"

if quickshell ipc --path "$config_dir" call chrome ping >/dev/null 2>&1; then
  exit 0
fi

exec uwsm-app -- quickshell --no-duplicate --daemonize --path "$config_dir"
