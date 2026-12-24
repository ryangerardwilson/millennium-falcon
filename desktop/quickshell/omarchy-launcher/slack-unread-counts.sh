#!/usr/bin/env bash
# Desk counts for the launcher. Reads the local desk list and the Slack board.
# Names and presets come from the desk file, not from this script.
set -euo pipefail

PATH="${HOME}/.local/bin:/usr/local/bin:/usr/bin:/bin:${PATH:-/usr/bin}"
slk_bin="${SLK_BIN:-mf}"
desks_file="${TESSERACT_DESKS:-$HOME/.mf/config/desks.json}"
if [[ -z "${TESSERACT_DESKS:-}" && ! -r "$desks_file" ]]; then
  desks_file="$HOME/.tesseract/config/desks.json"
fi
if [[ -z "${TESSERACT_DESKS:-}" && ! -r "$desks_file" ]]; then
  desks_file="${XDG_CONFIG_HOME:-$HOME/.config}/tesseract/desks.json"
fi

command -v "$slk_bin" >/dev/null 2>&1 || [[ -x "$slk_bin" ]] || exit 1
[[ -r "$desks_file" ]] || {
  printf '%s\n' '{"contract_id":"omarchy_slack_desk_counts","schema_version":2,"ok":true,"updated_at":null,"desks":[]}'
  exit 0
}

"$slk_bin" slack show | jq -c --slurpfile cfg "$desks_file" '
  def rows(preset):
    [ .workspaces[]?
      | select(.preset == preset)
      | ((.dms // []) | length)
        + ((.tagged // []) | length)
        + ((.aware // []) | length)
    ] | add // 0;
  def stamp:
    if ((.refreshed_at // "") | length) == 0 then null
    else (.refreshed_at | fromdateiso8601)
    end;
  . as $board
  | ($board | stamp) as $updated
  | [($cfg[0].desks // [])[] | select(.slack_preset != null and .slack_preset != "") | . as $desk | {
      id: $desk.id,
      title: ($desk.title // $desk.id),
      ok: true,
      count: ($board | rows($desk.slack_preset)),
      stale: false,
      updated_at: $updated
    }] as $desks
  | {
      contract_id: "omarchy_slack_desk_counts",
      schema_version: 2,
      ok: true,
      updated_at: $updated,
      desks: $desks
    }
  | . as $body
  | reduce $desks[] as $desk ($body; .[$desk.id] = ($desk | del(.id, .title)))
'
