#!/usr/bin/env bash
set -euo pipefail

mode="${1:-hub}"
config_dir="@HOME@/.config/quickshell/omarchy-launcher"
state_dir="${XDG_RUNTIME_DIR:-/tmp}"
mode_path="$state_dir/omarchy-launcher-mode"

case "$mode" in
  hub|apps|tmux|books|shaders|musica|slack) ;;
  *) mode="hub" ;;
esac

printf '%s\n' "$mode" >"$mode_path"

if quickshell ipc --path "$config_dir" call launcher "$mode" >/dev/null 2>&1; then
  exit 0
fi

exec uwsm-app -- quickshell --no-duplicate --path "$config_dir"
