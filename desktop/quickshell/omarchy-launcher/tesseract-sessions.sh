#!/usr/bin/env bash
set -euo pipefail

tm_bin="@HOME@/.local/bin/tesseract"
action="${1:-list}"

case "$action" in
  list)
    "$tm_bin" quickshell list
    ;;
  create)
    session="${2:-}"
    if [[ -z "$session" || "$session" == *:* || "$session" == *$'\n'* || "$session" == *$'\r'* || "$session" == *$'\t'* ]]; then
      exit 2
    fi
    tmux has-session -t "=${session}" 2>/dev/null || tmux new-session -d -s "$session"
    "$tm_bin" snapshot sessions >/dev/null 2>&1 || true
    "$tm_bin" quickshell list
    ;;
  delete)
    session="${2:-}"
    if [[ -z "$session" || "$session" == "index" || "$session" == *:* || "$session" == *$'\n'* || "$session" == *$'\r'* || "$session" == *$'\t'* ]]; then
      exit 2
    fi
    tmux has-session -t "=${session}" 2>/dev/null && tmux kill-session -t "=${session}"
    "$tm_bin" snapshot sessions >/dev/null 2>&1 || true
    "$tm_bin" quickshell list
    ;;
  rename)
    old="${2:-}"
    new="${3:-}"
    if [[ -z "$old" || -z "$new" || "$old" == "index" || "$new" == "index" || "$old" == *:* || "$new" == *:* || "$old" == *$'\n'* || "$new" == *$'\n'* || "$old" == *$'\r'* || "$new" == *$'\r'* || "$old" == *$'\t'* || "$new" == *$'\t'* ]]; then
      exit 2
    fi
    if [[ "$old" != "$new" ]]; then
      tmux rename-session -t "=${old}" "$new"
      "$tm_bin" snapshot sessions >/dev/null 2>&1 || true
    fi
    "$tm_bin" quickshell list
    ;;
  *)
    printf 'Usage: %s list|create NAME|delete NAME|rename OLD NEW\n' "$(basename "$0")" >&2
    exit 2
    ;;
esac
