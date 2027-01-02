#!/usr/bin/env bash
set -euo pipefail

power_dir="${POWER_SUPPLY_DIR:-/sys/class/power_supply}"
shader_helper="${SHADER_HELPER:-@HOME@/.config/hypr/apply-screen-shader.sh}"
state_dir="${SHADER_STATE_DIR:-@HOME@/.local/state/hypr}"
apply_shader="${POWER_STATE_APPLY_SHADER:-1}"
powersaver_file="${POWERSAVER_STATE_FILE:-@HOME@/.mf/state/powersaver}"

battery=""
battery_status=""
has_battery=0
has_mains=0
mains_online=0

shopt -s nullglob
for supply in "$power_dir"/BAT*; do
  [[ -r "$supply/capacity" ]] || continue
  raw_cap="$(tr -d '[:space:]' <"$supply/capacity" 2>/dev/null || true)"
  if [[ "$raw_cap" =~ ^[0-9]+$ ]]; then
    battery="$raw_cap"
    has_battery=1
    if [[ -r "$supply/status" ]]; then
      battery_status="$(tr -d '\r\n' <"$supply/status" 2>/dev/null || true)"
    fi
    break
  fi
done

for supply in "$power_dir"/*; do
  [[ -r "$supply/type" && -r "$supply/online" ]] || continue
  stype="$(tr -d '[:space:]' <"$supply/type" 2>/dev/null || true)"
  if [[ "$stype" == "Mains" ]]; then
    has_mains=1
    sonline="$(tr -d '[:space:]' <"$supply/online" 2>/dev/null || true)"
    if [[ "$sonline" == "1" ]]; then
      mains_online=1
      break
    fi
  fi
done
shopt -u nullglob

on_ac=true
if (( has_battery )); then
  if (( has_mains )); then
    if (( mains_online )); then
      on_ac=true
    else
      on_ac=false
    fi
  elif [[ "${battery_status,,}" == "discharging" ]]; then
    on_ac=false
  fi
fi

powersaver=false
if [[ -r "$powersaver_file" ]]; then
  ps_val="$(tr -d '[:space:]' <"$powersaver_file" 2>/dev/null || true)"
  if [[ "${ps_val,,}" == "on" ]]; then
    powersaver=true
  fi
fi

animations_enabled=false
if [[ "$on_ac" == "true" && "$powersaver" == "false" ]]; then
  animations_enabled=true
fi

low_battery=false
if (( has_battery )) && (( battery <= 10 )); then
  low_battery=true
fi

if [[ "$apply_shader" == "1" && -x "$shader_helper" ]]; then
  marker="$state_dir/low-battery-red-shader"
  if [[ "$low_battery" == "true" ]]; then
    current="$("$shader_helper" current 2>/dev/null | tr -d '[:space:]' || printf 'off')"
    if [[ ! -f "$marker" ]]; then
      mkdir -p "$state_dir"
      printf '%s\n' "${current:-off}" >"$marker"
    fi
    if [[ "$current" != "red" ]]; then
      "$shader_helper" apply red >/dev/null 2>&1 || true
    fi
  elif [[ -f "$marker" ]]; then
    prev="$(tr -d '[:space:]' <"$marker" 2>/dev/null || printf 'off')"
    rm -f "$marker"
    current="$("$shader_helper" current 2>/dev/null | tr -d '[:space:]' || printf 'off')"
    if [[ "$current" == "red" ]]; then
      "$shader_helper" apply "${prev:-off}" >/dev/null 2>&1 || true
    fi
  fi
fi

if (( has_battery )); then
  bat_json="$battery"
else
  bat_json="null"
fi
esc_status="${battery_status//\\/\\\\}"
esc_status="${esc_status//\"/\\\"}"
printf '{"on_ac":%s,"powersaver":%s,"animations_enabled":%s,"battery":%s,"battery_status":"%s","low_battery":%s}\n' \
  "$on_ac" "$powersaver" "$animations_enabled" "$bat_json" "$esc_status" "$low_battery"
