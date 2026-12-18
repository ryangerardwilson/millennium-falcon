#!/usr/bin/env bash
set -euo pipefail

mode_path="${XDG_RUNTIME_DIR:-/tmp}/omarchy-launcher-mode"
mode="$(cat "$mode_path" 2>/dev/null || printf 'hub')"

case "$mode" in
  hub|apps|tmux|books|shaders|musica|slack) printf '%s\n' "$mode" ;;
  *) printf 'hub\n' ;;
esac
