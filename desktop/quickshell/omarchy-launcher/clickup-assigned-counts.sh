#!/usr/bin/env bash
set -uo pipefail

api_base="${CLICKUP_API_BASE_URL:-https://api.clickup.com/api/v2}"
curl_bin="${CLICKUP_CURL_BIN:-curl}"
request_timeout="${CLICKUP_REQUEST_TIMEOUT:-10}"
# PF-2: serves the 60 FPS Quickshell launcher open budget; ClickUp API is the
# source of truth; a killed background refresh only leaves stale cached counts
# until the next --refresh run.
cache_path="${CLICKUP_COUNT_CACHE_PATH:-${XDG_CACHE_HOME:-$HOME/.cache}/omarchy-launcher/clickup-assigned-counts.json}"
now="${CLICKUP_NOW_EPOCH:-$(date +%s)}"
mode="${1:---refresh}"

case "$mode" in
  --cached|--refresh) ;;
  *)
    printf 'usage: %s [--cached|--refresh]\n' "${0##*/}" >&2
    exit 2
    ;;
esac

umask 077

load_token() {
  local variable="$1"
  local op_ref="$2"
  local token_file="${OP_SERVICE_ACCOUNT_TOKEN_FILE:-$HOME/.mf/secrets/r2d2/pass/service-account-token}"
  [[ -r "$token_file" ]] || token_file="$HOME/.config/c3po/pass/service-account-token"
  local value

  [[ -n "${!variable:-}" ]] && return 0
  if [[ -z "${OP_SERVICE_ACCOUNT_TOKEN:-}" && -r "$token_file" ]]; then
    OP_SERVICE_ACCOUNT_TOKEN="$(tr -d '\n' < "$token_file")"
    export OP_SERVICE_ACCOUNT_TOKEN
  fi
  [[ -n "${OP_SERVICE_ACCOUNT_TOKEN:-}" ]] || return 1
  command -v op >/dev/null 2>&1 || return 1
  value="$(op read "$op_ref" 2>/dev/null)" || return 1
  [[ -n "$value" ]] || return 1
  printf -v "$variable" '%s' "$value"
  export "$variable"
}

desks_file="${TESSERACT_DESKS:-$HOME/.mf/config/desks.json}"
if [[ -z "${TESSERACT_DESKS:-}" && ! -r "$desks_file" ]]; then
  desks_file="$HOME/.tesseract/config/desks.json"
fi
if [[ -z "${TESSERACT_DESKS:-}" && ! -r "$desks_file" ]]; then
  desks_file="${XDG_CONFIG_HOME:-$HOME/.config}/tesseract/desks.json"
fi

desk_entries_from_object() {
  jq -c '
    def meta: ["contract_id", "schema_version", "ok", "updated_at", "desks"];
    def entry: . + {stale: (.stale // false)};
    if (.desks | type) == "array" then
      .desks
    else
      [to_entries[]
        | select(.value | type == "object")
        | select(.key as $k | meta | index($k) | not)
        | {id: .key, title: (.key | ascii_upcase)} + (.value | entry)]
    end
  '
}

valid_cache() {
  jq -e '
    .contract_id == "omarchy_clickup_assigned_counts" and
    (.schema_version == 1 or .schema_version == 2) and
    (.updated_at | type == "number") and
    ((.desks | type) == "array" or ([to_entries[] | select(.value | type == "object")] | length) > 0)
  ' "$cache_path" >/dev/null 2>&1
}

normalize_cache() {
  jq -c '
    def meta: ["contract_id", "schema_version", "ok", "updated_at", "desks"];
    . as $root
    | .schema_version = 2
    | .desks = (
        if (.desks | type) == "array" then .desks
        else
          [to_entries[]
            | select(.value | type == "object")
            | select(.key as $k | meta | index($k) | not)
            | {id: .key, title: (.key | ascii_upcase)} + .value + {
                updated_at: (.value.updated_at // $root.updated_at),
                stale: (.value.stale // false)
              }]
        end
      )
    | .updated_at = ([$root.updated_at] + [.desks[].updated_at] | map(select(type == "number")) | if length > 0 then max else null end)
    | . as $body
    | reduce $body.desks[] as $desk ($body; .[$desk.id] = ($desk | del(.id, .title)))
  ' "$cache_path"
}

empty_payload() {
  jq -cn '{
    contract_id: "omarchy_clickup_assigned_counts",
    schema_version: 2,
    ok: false,
    updated_at: null,
    desks: []
  }'
}

cached_json="{}"
if [[ -r "$cache_path" ]] && valid_cache; then
  cached_json="$(normalize_cache)"
fi

if [[ "$mode" == "--cached" ]]; then
  if jq -e '(.desks | type) == "array"' >/dev/null 2>&1 <<<"$cached_json"; then
    jq -c '
      .ok = false
      | .desks |= map(.stale = (.ok == true))
      | . as $body
      | reduce .desks[] as $desk ($body; .[$desk.id] = ($desk | del(.id, .title)))
    ' <<<"$cached_json"
  else
    empty_payload
  fi
  exit 0
fi

api_get() {
  local token="$1"
  local endpoint="$2"
  shift 2
  "$curl_bin" \
    --fail \
    --silent \
    --show-error \
    --max-time "$request_timeout" \
    --get \
    --header "Authorization: $token" \
    "$@" \
    "$api_base$endpoint"
}

workspace_count() {
  local token="$1"
  local workspace_name="$2"
  local user_json teams_json user_id workspace_id tasks_json page_count
  local page=0
  local total=0

  user_json="$(api_get "$token" "/user")" || return 1
  user_id="$(jq -er '.user.id' <<<"$user_json")" || return 1

  teams_json="$(api_get "$token" "/team")" || return 1
  workspace_id="$(jq -er --arg workspace "$workspace_name"     '[.teams[] | select(.name == $workspace) | .id][0]' <<<"$teams_json")" || return 1

  while (( page < 100 )); do
    tasks_json="$(api_get "$token" "/team/$workspace_id/task"       --data-urlencode "assignees[]=$user_id"       --data-urlencode "include_closed=false"       --data-urlencode "subtasks=true"       --data-urlencode "page=$page")" || return 1
    page_count="$(jq -er '.tasks | length' <<<"$tasks_json")" || return 1
    total=$((total + page_count))
    (( page_count < 100 )) && break
    page=$((page + 1))
  done

  (( page < 100 )) || return 1
  printf '%s\n' "$total"
}

fallback_entry() {
  local key="$1"
  local cached_entry

  cached_entry="$(jq -cer --arg key "$key" '
    .[$key]
    | select(.ok == true)
    | select(.count | type == "number")
    | select(.updated_at | type == "number")
    | . + {stale: true}
  ' <<<"$cached_json" 2>/dev/null || true)"

  if [[ -n "$cached_entry" ]]; then
    printf '%s\n' "$cached_entry"
  else
    printf '%s\n' '{"ok":false,"count":null,"stale":false,"updated_at":null}'
  fi
}

entry_for() {
  local key="$1"
  local variable="$2"
  local fragment="$3"
  local workspace_name="$4"
  local token count

  if ! load_token "$variable" "$fragment"; then
    fallback_entry "$key"
    return
  fi

  token="${!variable}"
  if count="$(workspace_count "$token" "$workspace_name")"; then
    jq -cn --argjson count "$count" --argjson updated_at "$now"       '{ok:true,count:$count,stale:false,updated_at:$updated_at}'
  else
    fallback_entry "$key"
  fi
}

desks_json='[]'
if [[ -n "${TESSERACT_DESKS:-}" ]]; then
  if [[ -r "$desks_file" ]]; then
    desks_json="$(jq -c '.desks // []' "$desks_file")"
  fi
else
  mf_bin="${MF_BIN:-mf}"
  if command -v "$mf_bin" >/dev/null 2>&1 || [[ -x "$mf_bin" ]]; then
    projected="$($mf_bin config desks 2>/dev/null || true)"
    if [[ -n "$projected" ]] && jq -e '(.desks | type) == "array" and (.desks | length) > 0' >/dev/null 2>&1 <<<"$projected"; then
      desks_json="$(jq -c '.desks' <<<"$projected")"
    fi
  fi
  if [[ "$desks_json" == '[]' && -r "$desks_file" ]]; then
    desks_json="$(jq -c '.desks // []' "$desks_file")"
  fi
fi

built='[]'
while IFS= read -r desk; do
  [[ -n "$desk" ]] || continue
  id="$(jq -r '.id' <<<"$desk")"
  title="$(jq -r '.title // .id' <<<"$desk")"
  variable="$(jq -r '.clickup_token_env // ""' <<<"$desk")"
  fragment="$(jq -r '.clickup_op // ""' <<<"$desk")"
  workspace_name="$(jq -r '.clickup_workspace // ""' <<<"$desk")"
  [[ -n "$id" && -n "$variable" && -n "$workspace_name" ]] || continue
  entry="$(entry_for "$id" "$variable" "$fragment" "$workspace_name")"
  entry="$(jq -c --arg id "$id" --arg title "$title" '. + {id: $id, title: $title}' <<<"$entry")"
  built="$(jq -c --argjson entry "$entry" '. + [$entry]' <<<"$built")"
done < <(jq -c '.[]' <<<"$desks_json")

payload="$(jq -cn --argjson desks "$built" '
  . as $ignore
  | {
      contract_id: "omarchy_clickup_assigned_counts",
      schema_version: 2,
      desks: $desks,
      ok: (($desks | length) > 0 and all($desks[]; .ok == true and (.stale | not))),
      updated_at: ([$desks[].updated_at] | map(select(type == "number")) | if length > 0 then max else null end)
    }
  | . as $body
  | reduce $desks[] as $desk ($body; .[$desk.id] = ($desk | del(.id, .title)))
')"

if jq -e '[.desks[]?] | any(.ok == true and (.stale | not))' >/dev/null <<<"$payload"; then
  cache_dir="$(dirname "$cache_path")"
  mkdir -p "$cache_dir"
  cache_tmp="$(mktemp "$cache_dir/.clickup-assigned-counts.XXXXXX")"
  printf '%s\n' "$payload" >"$cache_tmp"
  chmod 600 "$cache_tmp"
  mv -f "$cache_tmp" "$cache_path"
fi

printf '%s\n' "$payload"
