#!/usr/bin/env bash
set -euo pipefail

session="${1:-}"

if [[ -z "$session" || "$session" == *:* || "$session" == *$'\n'* || "$session" == *$'\r'* || "$session" == *$'\t'* ]]; then
  exit 2
fi

terminal_cwd() {
  local cwd
  cwd="$(omarchy-cmd-terminal-cwd 2>/dev/null || true)"
  if [[ -n "$cwd" ]]; then
    printf '%s\n' "$cwd"
  else
    printf '%s\n' "$HOME"
  fi
}

switch_workspace_one() {
  @HOME@/.config/hypr/switch-workspace-shader.sh 1 >/dev/null 2>&1 \
    || hyprctl dispatch 'hl.dsp.focus({ workspace = "1" })' >/dev/null 2>&1 \
    || true
  rm -f "$HOME/.local/state/hypr/screen-shader-enabled"
  hyprctl keyword decoration:screen_shader '[[EMPTY]]' >/dev/null 2>&1 || true
}

wait_for_workspace_one() {
  local active
  for _ in $(seq 1 25); do
    active="$(hyprctl activeworkspace -j 2>/dev/null | jq -r '.id // 0' 2>/dev/null || printf '0')"
    if [[ "$active" == "1" ]]; then
      return 0
    fi
    sleep 0.02
  done
}

find_tmux_client() {
  local explicit
  explicit="$(
    hyprctl clients -j 2>/dev/null \
      | jq -r '.[] | select((.mapped // false) and (.hidden | not) and ((.class // "") == "omarchy-tmux" or (.initialClass // "") == "omarchy-tmux" or (.title // "") == "TMUX")) | [.address, (.workspace.id | tostring)] | @tsv' \
      | head -n 1
  )"
  if [[ -n "$explicit" ]]; then
    printf '%s\n' "$explicit"
    return 0
  fi
}

@HOME@/.local/bin/tesseract quickshell select "$session" >/dev/null 2>&1 || true

switch_workspace_one
wait_for_workspace_one

reveal_tmux_client() {
  local address="$1"
  # The launcher keeps exclusive keyboard focus until this script exits.
  setsid -f bash -c '
    address="$1"
    for _ in $(seq 1 40); do
      if ! hyprctl layers -j 2>/dev/null | grep -q omarchy-launcher; then
        break
      fi
      sleep 0.05
    done
    hyprctl dispatch "hl.dsp.window.move({ workspace = \"1\", follow = false, window = \"address:${address}\" })" >/dev/null 2>&1 || true
    hyprctl dispatch "hl.dsp.focus({ workspace = \"1\" })" >/dev/null 2>&1 || true
    hyprctl dispatch "hl.dsp.focus({ window = \"address:${address}\" })" >/dev/null 2>&1 || true
  ' bash "$address" >/dev/null 2>&1
}

if existing="$(find_tmux_client)" && [[ -n "$existing" ]]; then
  IFS=$'\t' read -r address workspace <<<"$existing"
  reveal_tmux_client "$address"
  exit 0
fi

cwd="$(terminal_cwd)"
setsid -f uwsm-app -- xdg-terminal-exec \
  --app-id=omarchy-tmux \
  --title=TMUX \
  --dir="$cwd" \
  bash -lc '
    tmux attach-session -t "=$1"
    rc=$?
    if [ "$rc" -ne 0 ]; then
      printf "tmux attach failed (%s) for session %s\n" "$rc" "$1" >&2
      sleep 4
    fi
    exit "$rc"
  ' bash "$session" >/dev/null 2>&1
