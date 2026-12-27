#!/usr/bin/env bash
set -euo pipefail

# Quickshell runs this script with a minimal environment; tm/tmux need a normal user PATH and runtime dir.
export HOME="${HOME:-@HOME@}"
export PATH="${HOME}/.local/bin:/usr/local/bin:/usr/bin:/bin"
if [[ -z "${XDG_RUNTIME_DIR:-}" && -d "/run/user/$(id -u)" ]]; then
  export XDG_RUNTIME_DIR="/run/user/$(id -u)"
fi
# A client-specific TMUX value breaks non-interactive tm/tmux queries from the bar.
unset TMUX

active_workspace_json="$(hyprctl activeworkspace -j 2>/dev/null || printf '{}')"
active_id="$(jq -r '.id // 0' <<<"$active_workspace_json" 2>/dev/null || printf '0')"

workspaces_raw="$(hyprctl workspaces -j 2>/dev/null || printf '[]')"
workspaces_json="$(
  jq --argjson active "$active_id" '
	    (
	      map(select(.id > 0) | { id, name, windows })
	      + if $active > 0 then [{ id: $active, name: ($active | tostring), windows: 0 }] else [] end
	    )
	    | sort_by(.id)
	    | group_by(.id)
	    | map(max_by(.windows))
	    | map(select(.windows > 0 or .id == $active))
	    | map(. + { active: (.id == $active), visible: true })
	    | sort_by(.id)
	  ' <<<"$workspaces_raw" 2>/dev/null || printf '[]'
)"
workspaces_json="${workspaces_json:-[]}"

read -r _ user nice system idle iowait irq softirq steal _ < /proc/stat
total=$((user + nice + system + idle + iowait + irq + softirq + steal))
idle_all=$((idle + iowait))
cpu_state="${XDG_RUNTIME_DIR:-/tmp}/omarchy-quickshell-bar-cpu"
cpu=0
if [[ -r "$cpu_state" ]]; then
  read -r prev_total prev_idle < "$cpu_state" || true
  total_delta=$((total - ${prev_total:-0}))
  idle_delta=$((idle_all - ${prev_idle:-0}))
  if (( total_delta > 0 )); then
    cpu=$(((100 * (total_delta - idle_delta)) / total_delta))
  fi
fi
printf '%s %s\n' "$total" "$idle_all" > "$cpu_state"

mem="$(
  awk '
    /MemTotal/ { total=$2 }
    /MemAvailable/ { available=$2 }
    END {
      if (total > 0) printf "%d", ((total - available) * 100 / total);
      else printf "0";
    }
  ' /proc/meminfo
)"

storage="$(
  df -P / 2>/dev/null \
    | awk 'NR == 2 { gsub("%", "", $5); print $5 }'
)"

battery_capacity=""
battery_status=""
power_helper="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/power-state.sh"
if [[ -x "$power_helper" ]]; then
  "$power_helper" >/dev/null 2>&1 || true
fi
battery_dir="$(find /sys/class/power_supply -maxdepth 1 -type l -name 'BAT*' -print -quit 2>/dev/null || true)"
if [[ -n "$battery_dir" ]]; then
  battery_capacity="$(cat "$battery_dir/capacity" 2>/dev/null || true)"
  battery_status="$(cat "$battery_dir/status" 2>/dev/null || true)"
fi

clean_json='{"running":false,"started_at":""}'
clean_status="${HOME:-}/.mf/state/clean/status.json"
if [[ ! -f "$clean_status" ]]; then
  clean_status="${HOME:-}/.tesseract/state/clean/status.json"
fi
if [[ -f "$clean_status" ]] && jq -e . >/dev/null 2>&1 <<<"$(cat "$clean_status")"; then
  clean_json="$(jq -c . "$clean_status")"
fi

gmail_json='{"running":false,"task":"","started_at":""}'
gmail_status="${HOME:-}/.mf/state/gmail/status.json"
if [[ -f "$gmail_status" ]] && jq -e . >/dev/null 2>&1 <<<"$(cat "$gmail_status")"; then
  gmail_json="$(jq -c . "$gmail_status")"
fi

c3po_json='{"running":false,"task":"","started_at":""}'
c3po_status="${HOME:-}/.mf/state/c3po/status.json"
if [[ -f "$c3po_status" ]] && jq -e . >/dev/null 2>&1 <<<"$(cat "$c3po_status")"; then
  c3po_json="$(jq -c . "$c3po_status")"
fi

looptab_json='{"running":false,"count":0,"jobs":[]}'
if command -v mf >/dev/null 2>&1; then
  looptab_raw="$(mf cockpit looptab status json 2>/dev/null || true)"
  if jq -e . >/dev/null 2>&1 <<<"$looptab_raw"; then
    looptab_json="$(jq -c . <<<"$looptab_raw")"
  fi
fi

agents_json='{"total":0,"working":0,"idle":0,"sessions":[]}'
tm_bin="${TM_BIN:-${HOME:-@HOME@}/.local/bin/mf}"
if [[ -x "$tm_bin" ]]; then
  tm_raw="$("$tm_bin" quickshell list 2>/dev/null || true)"
  if jq -e '.sessions | type == "array"' >/dev/null 2>&1 <<<"$tm_raw"; then
    agents_json="$(
      jq -c '
        {
          total: ([.sessions[] | (.agent_total // 0)] | add // 0),
          working: ([.sessions[] | (.agent_working // 0)] | add // 0),
          idle: ([.sessions[] | (.agent_idle // 0)] | add // 0),
          sessions: [
            .sessions[]
            | select((.agent_total // 0) > 0)
            | {
                name,
                attached,
                last_attached,
                agent_total,
                agent_working,
                agent_idle,
                agent_unseen: (.agent_unseen // 0)
              }
          ]
        }
      ' <<<"$tm_raw"
    )"
  fi
fi

usage_json='{"codex":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":""},"grok":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":""},"agy":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","windows":{"session":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","mark":"5H","window_label":"5 hours"},"weekly":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","mark":"WK","window_label":""}}}},"claude":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","windows":{"session":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","mark":"5H","window_label":"5 hours"},"weekly":{"ok":false,"remaining":0,"used":0,"reset_at":0,"reset_label":"","plan":"","mark":"WK","window_label":""}}}}'
# USAGE_LIMITS_BIN, when set, runs in place of the sibling usage-limits.py, as TM_BIN replaces tesseract.
usage_raw=""
usage_helper="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/usage-limits.py"
if [[ -n "${USAGE_LIMITS_BIN:-}" ]]; then
  if [[ -x "$USAGE_LIMITS_BIN" ]]; then
    usage_raw="$(timeout 3 "$USAGE_LIMITS_BIN" 2>/dev/null || true)"
  fi
elif command -v python3 >/dev/null 2>&1 && [[ -x "$usage_helper" || -f "$usage_helper" ]]; then
  usage_raw="$(timeout 3 python3 "$usage_helper" 2>/dev/null || true)"
fi
if jq -e '.codex and .grok' >/dev/null 2>&1 <<<"$usage_raw"; then
  usage_json="$(jq -c . <<<"$usage_raw")"
fi

jq -n \
  --argjson workspaces "$workspaces_json" \
  --argjson activeWorkspace "$active_id" \
  --argjson cpu "${cpu:-0}" \
  --argjson mem "${mem:-0}" \
  --argjson storage "${storage:-0}" \
  --argjson looptab "$looptab_json" \
  --argjson clean "$clean_json" \
  --argjson gmail "$gmail_json" \
  --argjson c3po "$c3po_json" \
  --argjson agents "$agents_json" \
  --argjson usage "$usage_json" \
  --arg batteryCapacity "$battery_capacity" \
  --arg batteryStatus "$battery_status" \
  '{
    workspaces: $workspaces,
    activeWorkspace: $activeWorkspace,
    looptab: $looptab,
    clean: $clean,
    gmail: $gmail,
    c3po: $c3po,
    agents: $agents,
    usage: $usage,
    system: {
      cpu: $cpu,
      mem: $mem,
      storage: $storage,
      batteryCapacity: $batteryCapacity,
      batteryStatus: $batteryStatus
    }
  }'
