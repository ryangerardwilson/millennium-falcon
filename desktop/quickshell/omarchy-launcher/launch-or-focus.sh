#!/usr/bin/env bash
set -euo pipefail

app="${1:-}"
mode="${2:-}"
bible_pdf="$HOME/Books/1611_king_james_the_holy_bible.pdf"
antifragile_pdf="$HOME/Books/2012_taleb_antifragile.pdf"

usage() {
  printf 'Usage: %s tmux|terminal|browser|firefox|files|crusade|musica|1password|grok-bot|rawmakase|doom|bible|antifragile [--check-open]\n' "$(basename "$0")" >&2
}

case "$mode" in
  ""|--check-open) ;;
  *)
    usage
    exit 2
    ;;
esac

target_workspace() {
  case "$app" in
    tmux|bible|antifragile) printf '1\n' ;;
    terminal|browser|firefox|files|crusade|musica|1password|grok-bot|rawmakase|doom) active_workspace ;;
    *) return 1 ;;
  esac
}

active_workspace() {
  local workspace
  workspace="$(hyprctl activeworkspace -j 2>/dev/null | jq -r '.id // 0' 2>/dev/null || printf '0')"

  if [[ "$workspace" =~ ^[0-9]+$ && "$workspace" -gt 0 ]]; then
    printf '%s\n' "$workspace"
  else
    printf '3\n'
  fi
}

terminal_cwd() {
  local cwd
  cwd="$(omarchy-cmd-terminal-cwd 2>/dev/null || true)"
  if [[ -n "$cwd" ]]; then
    printf '%s\n' "$cwd"
  else
    printf '%s\n' "$HOME"
  fi
}

pid_cmdline() {
  local pid="$1"
  if [[ "$pid" =~ ^[0-9]+$ && -r "/proc/$pid/cmdline" ]]; then
    tr '\0' ' ' <"/proc/$pid/cmdline"
  fi
}

pid_cwd() {
  local pid="$1"
  if [[ "$pid" =~ ^[0-9]+$ && -e "/proc/$pid/cwd" ]]; then
    readlink -f "/proc/$pid/cwd" 2>/dev/null || true
  fi
}

client_matches() {
  local address="$1" workspace="$2" class="$3" initial_class="$4" title="$5" pid="$6"
  local lc_class="${class,,}"
  local lc_initial="${initial_class,,}"
  local lc_title="${title,,}"
  local cmdline cwd

  cmdline="$(pid_cmdline "$pid")"
  cwd="$(pid_cwd "$pid")"

  case "$app" in
    tmux)
      [[ "$lc_class" == "omarchy-tmux" \
        || "$lc_initial" == "omarchy-tmux" \
        || "$title" == "TMUX" \
        || "$cmdline" == *"@HOME@/.local/bin/mf"* \
        || "$cmdline" == *"@HOME@/.mf/bin/mf"* ]]
      ;;
    terminal)
      [[ "$lc_class" == "omarchy-terminal" \
        || "$lc_initial" == "omarchy-terminal" \
        || "$cmdline" == *"--app-id=omarchy-terminal"* ]]
      ;;
    browser)
      [[ ( "$lc_class" == *"chromium"* || "$lc_initial" == *"chromium"* || "$lc_class" == *"chrome"* || "$lc_initial" == *"chrome"* ) \
        && "$cmdline" != *".openclaw"* \
        && "$cmdline" != *"--remote-debugging-port=18800"* ]]
      ;;
    firefox)
      [[ "$lc_class" == *"firefox"* \
        || "$lc_initial" == *"firefox"* \
        || "$cmdline" == *"/usr/bin/firefox"* \
        || "$cmdline" == *"/usr/lib/firefox/firefox"* ]]
      ;;
    files)
      [[ "$lc_class" == "folio" \
        || "$lc_initial" == "folio" \
        || "$cmdline" == *"/usr/bin/folio"* ]]
      ;;
    crusade)
      [[ "$lc_class" == "org.omarchy.crusade" \
        || "$lc_initial" == "org.omarchy.crusade" ]]
      ;;
    musica)
      [[ "$lc_class" == "org.omarchy.musica" \
        || "$lc_class" == "omarchy-musica" \
        || "$lc_initial" == "org.omarchy.musica" \
        || "$lc_initial" == "omarchy-musica" \
        || "$title" == "MUSICA" \
        || "$cmdline" == *"@HOME@/.local/bin/mf r3x"* ]]
      ;;
    1password)
      [[ "$lc_class" == "1password" \
        || "$lc_initial" == "1password" \
        || "$lc_title" == *"1password"* \
        || "$cmdline" == *"/opt/1Password/1password"* \
        || "$cmdline" == *"/usr/bin/1password"* ]]
      ;;
    grok-bot)
      [[ "$lc_class" == "grok-bot" \
        || "$lc_initial" == "grok-bot" \
        || "$lc_title" == *"grok bot"* \
        || "$cmdline" == *"/opt/Grok Bot/grok-bot"* \
        || "$cmdline" == *"/usr/bin/grok-bot"* ]]
      ;;
    rawmakase)
      [[ "$lc_class" == "rawmakase" \
        || "$lc_class" == "io.github.pch.rawmakase" \
        || "$lc_initial" == "rawmakase" \
        || "$lc_initial" == "io.github.pch.rawmakase" \
        || "$lc_title" == *"rawmakase"* \
        || "$cmdline" == *"/usr/bin/rawmakase"* \
        || "$cmdline" == *"/usr/lib/rawmakase/rawmakase"* ]]
      ;;
    doom)
      [[ "$lc_class" == "doomretro" \
        || "$lc_class" == "doom retro" \
        || "$lc_initial" == "doomretro" \
        || "$lc_initial" == "doom retro" \
        || "$lc_title" == *"doom retro"* \
        || "$cmdline" == *"/usr/bin/doomretro"* \
        || "$cmdline" == *"@HOME@/.local/bin/doom"* ]]
      ;;
    bible)
      [[ ( "$lc_class" == *"zathura"* || "$lc_initial" == *"zathura"* || "$cmdline" == *"zathura"* ) \
        && ( "$cmdline" == *"$bible_pdf"* || "$lc_title" == *"1611_king_james_the_holy_bible"* ) ]]
      ;;
    antifragile)
      [[ ( "$lc_class" == *"zathura"* || "$lc_initial" == *"zathura"* || "$cmdline" == *"zathura"* ) \
        && ( "$cmdline" == *"$antifragile_pdf"* || "$lc_title" == *"2012_taleb_antifragile"* ) ]]
      ;;
    *)
      return 1
      ;;
  esac
}

find_existing_client() {
  local required_workspace="${1:-}"
  local clients address workspace class initial_class title pid
  clients="$(hyprctl clients -j 2>/dev/null || printf '[]')"
  while IFS=$'\t' read -r address workspace class initial_class title pid; do
    [[ -n "$address" ]] || continue
    if [[ -n "$required_workspace" && "$workspace" != "$required_workspace" ]]; then
      continue
    fi
    if client_matches "$address" "$workspace" "$class" "$initial_class" "$title" "$pid"; then
      printf '%s\t%s\n' "$address" "$workspace"
      return 0
    fi
  done < <(
    jq -r '.[] | [.address, (.workspace.id | tostring), (.class // ""), (.initialClass // ""), (.title // ""), ((.pid // 0) | tostring)] | @tsv' <<<"$clients"
  )
  return 1
}

switch_workspace() {
  local workspace="$1"
  @HOME@/.config/hypr/switch-workspace-shader.sh "$workspace" >/dev/null 2>&1 \
    || hyprctl dispatch workspace "$workspace" >/dev/null 2>&1 \
    || true
  if [[ ! -f "$HOME/.local/state/hypr/low-battery-red-shader" ]]; then
    rm -f "$HOME/.local/state/hypr/screen-shader-enabled"
    hyprctl keyword decoration:screen_shader '[[EMPTY]]' >/dev/null 2>&1 || true
  fi
}

wait_for_workspace() {
  local workspace="$1" active
  for _ in $(seq 1 25); do
    active="$(hyprctl activeworkspace -j 2>/dev/null | jq -r '.id // 0' 2>/dev/null || printf '0')"
    if [[ "$active" == "$workspace" ]]; then
      return 0
    fi
    sleep 0.02
  done
}

prelaunch_delay() {
  sleep 0.06
}

focus_existing() {
  local address="$1" current_workspace="$2" target="$3"
  if [[ "$current_workspace" != "$target" ]]; then
    hyprctl dispatch "hl.dsp.window.move({ workspace = \"$target\", follow = false, window = \"address:$address\" })" >/dev/null 2>&1 || true
    switch_workspace "$target"
  fi
  hyprctl dispatch "hl.dsp.focus({ window = \"address:$address\" })" >/dev/null 2>&1 || true
}

wait_for_existing_client() {
  local required_workspace="${1:-}"
  local found attempts=60
  for _ in $(seq 1 "$attempts"); do
    if found="$(find_existing_client "$required_workspace")"; then
      printf '%s\n' "$found"
      return 0
    fi
    sleep 0.1
  done
  return 1
}

launch_new() {
  local cwd
  cwd="$(terminal_cwd)"

  if [[ "$(active_workspace)" != "$target" ]]; then
    switch_workspace "$target"
    wait_for_workspace "$target"
  fi
  prelaunch_delay

  case "$app" in
    tmux)
      setsid -f uwsm-app -- xdg-terminal-exec \
        --app-id=omarchy-tmux \
        --title=TMUX \
        --dir="$cwd" \
        bash -lc '@HOME@/.local/bin/mf index' >/dev/null 2>&1
      ;;
    terminal)
      setsid -f uwsm-app -- xdg-terminal-exec \
        --app-id=omarchy-terminal \
        --title=Terminal \
        --dir="$cwd" >/dev/null 2>&1
      ;;
    browser)
      setsid -f @HOME@/.config/hypr/launch-chromium-devtools.sh >/dev/null 2>&1
      ;;
    firefox)
      setsid -f uwsm-app -- firefox >/dev/null 2>&1
      if existing="$(wait_for_existing_client "$target")"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    files)
      setsid -f uwsm-app -- /usr/bin/folio >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    crusade)
      setsid -f uwsm-app -- /usr/bin/alacritty \
        --class org.omarchy.crusade \
        --title CRUSADE \
        -e @HOME@/.local/bin/mf cockpit crusade open >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    musica)
      setsid -f uwsm-app -- xdg-terminal-exec \
        --app-id=org.omarchy.musica \
        --title=MUSICA \
        --dir="$cwd" \
        bash -lc 'MUSICA_HIDE_COMMAND=@HOME@/.config/hypr/hide-tui-popup.sh @HOME@/.local/bin/mf r3x' >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    1password)
      setsid -f uwsm-app -- /opt/1Password/1password >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    grok-bot)
      setsid -f uwsm-app -- /usr/bin/grok-bot >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    rawmakase)
      setsid -f uwsm-app -- /usr/bin/rawmakase >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    doom)
      if [[ -x "@HOME@/.local/bin/doom" ]]; then
        setsid -f uwsm-app -- @HOME@/.local/bin/doom >/dev/null 2>&1
      else
        setsid -f uwsm-app -- env SDL_SOUNDFONTS=/usr/share/soundfonts/FluidR3_GM.sf2 /usr/bin/doomretro >/dev/null 2>&1
      fi
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    bible)
      if [[ ! -f "$bible_pdf" ]]; then
        notify-send "Bible PDF not found" "$bible_pdf" >/dev/null 2>&1 || true
        return 1
      fi
      setsid -f uwsm-app -- zathura "$bible_pdf" >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
    antifragile)
      if [[ ! -f "$antifragile_pdf" ]]; then
        notify-send "Anti Fragile PDF not found" "$antifragile_pdf" >/dev/null 2>&1 || true
        return 1
      fi
      setsid -f uwsm-app -- zathura "$antifragile_pdf" >/dev/null 2>&1
      if existing="$(wait_for_existing_client)"; then
        IFS=$'\t' read -r address current_workspace <<<"$existing"
        focus_existing "$address" "$current_workspace" "$target"
      fi
      ;;
  esac
}

if ! target="$(target_workspace)"; then
  usage
  exit 2
fi

if [[ "$mode" == "--check-open" ]]; then
  find_existing_client >/dev/null
  exit $?
fi

if [[ "$app" == "terminal" ]]; then
  launch_new
  exit $?
fi

search_workspace=""
case "$app" in
  browser|firefox) search_workspace="$target" ;;
esac

if existing="$(find_existing_client "$search_workspace")"; then
  IFS=$'\t' read -r address current_workspace <<<"$existing"
  focus_existing "$address" "$current_workspace" "$target"
else
  launch_new
fi
