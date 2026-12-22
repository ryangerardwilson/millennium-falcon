#!/usr/bin/env bash
set -euo pipefail

cdp_base="${CHROMIUM_CDP_BASE:-http://127.0.0.1:9222}"
action="${1:-list}"
target_id="${2:-}"

json_message() {
  jq -cn --arg message "$1" '{ok: false, message: $message, tabs: []}'
}

cdp_available() {
  curl -fsS "$cdp_base/json/version" >/dev/null 2>&1
}

active_chromium_title() {
  hyprctl activewindow -j 2>/dev/null \
    | jq -r 'select(((.class // "") | ascii_downcase | contains("chrom")) or ((.initialClass // "") | ascii_downcase | contains("chrom"))) | (.title // "")' \
    2>/dev/null || true
}

focus_chromium() {
  @HOME@/.config/quickshell/omarchy-launcher/launch-or-focus.sh browser >/dev/null 2>&1 || true
}

require_target_id() {
  case "$target_id" in
    ""|*[!A-Za-z0-9_-]*)
      printf 'Invalid Chromium target id\n' >&2
      exit 2
      ;;
  esac
}

list_tabs() {
  local active_title tabs_json

  if ! cdp_available; then
    json_message "CHROME DEBUG PORT IS OFF"
    return 0
  fi

  active_title="$(active_chromium_title)"
  tabs_json="$(curl -fsS "$cdp_base/json/list" 2>/dev/null || printf '[]')"

  jq -c --arg activeTitle "$active_title" '
    def clean_chrome_title:
      gsub(" - Chromium$"; "")
      | gsub(" - Google Chrome$"; "");

    def display_title:
      if (.title // "") == "" then (.url // "UNTITLED") else .title end;

    def domain_from_url:
      if test("^[A-Za-z][A-Za-z0-9+.-]*://") then
        (capture("^[A-Za-z][A-Za-z0-9+.-]*://(?<host>[^/:?#]*)").host // "")
      elif test("^about:") then
        "about"
      elif test("^chrome:") then
        "chrome"
      else
        .
      end
      | sub("^www\\."; "")
      | if . == "" then "tab" else . end;

    [
      .[]
      | select((.type // "") == "page")
      | . as $tab
      | (($tab | display_title | clean_chrome_title) as $title
      | (($activeTitle | clean_chrome_title) as $active
      | (($tab.url // "") | domain_from_url) as $domain
      | {
          id: ($tab.id // ""),
          title: $title,
          url: ($tab.url // ""),
          domain: $domain,
          active: ($active != "" and ($title == $active or ($active | contains($title)) or ($title | contains($active))))
        }))
    ] as $tabs
    | {ok: true, message: "", tabs: $tabs}
  ' <<<"$tabs_json"
}

activate_tab() {
  require_target_id
  curl -fsS "$cdp_base/json/activate/$target_id" >/dev/null
  focus_chromium
}

new_tab() {
  local tab_json tab_id

  if ! cdp_available; then
    setsid -f uwsm-app -- /usr/bin/google-chrome-stable about:blank >/dev/null 2>&1 || true
    focus_chromium
    return 0
  fi

  tab_json="$(curl -fsS -X PUT "$cdp_base/json/new?about:blank")"
  tab_id="$(jq -r '.id // empty' <<<"$tab_json")"
  if [[ -n "$tab_id" ]]; then
    curl -fsS "$cdp_base/json/activate/$tab_id" >/dev/null 2>&1 || true
  fi
  focus_chromium
}

close_tab() {
  require_target_id
  curl -fsS "$cdp_base/json/close/$target_id" >/dev/null
}

case "$action" in
  list)
    list_tabs
    ;;
  activate)
    activate_tab
    ;;
  new)
    new_tab
    ;;
  close)
    close_tab
    ;;
  *)
    printf 'Usage: %s list|new|activate TARGET_ID|close TARGET_ID\n' "$(basename "$0")" >&2
    exit 2
    ;;
esac
