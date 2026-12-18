#!/usr/bin/env bash
set -euo pipefail

action="${1:-list}"
target="${2:-}"
helper="$HOME/.config/hypr/apply-screen-shader.sh"

shader_row() {
  local id="$1"
  local name detail color
  case "$id" in
    off) name="Off"; detail="CLEAR"; color="#cfd8dc" ;;
    grayscale) name="Grayscale"; detail="GRAY"; color="#9ca3af" ;;
    red) name="Red"; detail="RED"; color="#f87171" ;;
    green) name="Green"; detail="GREEN"; color="#4ade80" ;;
    yellow) name="Yellow"; detail="YELLOW"; color="#facc15" ;;
    *) return 1 ;;
  esac
  jq -cn \
    --arg id "$id" \
    --arg name "$name" \
    --arg detail "$detail" \
    --arg color "$color" \
    --argjson active "$([[ "$id" == "$2" ]] && printf true || printf false)" \
    '{id:$id,name:$name,detail:$detail,color:$color,active:$active,tags:($id + " shader hyprland")}'
}

list_shaders() {
  local current
  current="$("$helper" current 2>/dev/null || printf 'off')"
  current="${current:-off}"
  {
    shader_row off "$current"
    shader_row grayscale "$current"
    shader_row red "$current"
    shader_row green "$current"
    shader_row yellow "$current"
  } | jq -s --arg current "$current" '{ok:true,message:"",current:$current,shaders:.}'
}

case "$action" in
  list)
    list_shaders
    ;;
  apply)
    "$helper" apply "$target"
    ;;
  *)
    printf 'Usage: %s list|apply <off|grayscale|red|green|yellow>\n' "$(basename "$0")" >&2
    exit 2
    ;;
esac
