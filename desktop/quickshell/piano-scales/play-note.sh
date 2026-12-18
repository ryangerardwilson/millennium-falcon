#!/usr/bin/env bash
set -u

midi="${1:-}"
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cache="${XDG_CACHE_HOME:-$HOME/.cache}/piano-scales"
synth="$here/synth-note.py"
python_bin="/usr/bin/python3"
play_bin=""

if [[ -x /usr/bin/pw-play ]]; then
  play_bin="/usr/bin/pw-play"
elif [[ -x /usr/bin/paplay ]]; then
  play_bin="/usr/bin/paplay"
fi

mkdir -p "$cache"

if [[ "$midi" == "warm" ]]; then
  "$python_bin" "$synth" --warm --cache "$cache" >/dev/null 2>&1 || true
  exit 0
fi

if [[ ! "$midi" =~ ^[0-9]+$ ]] || (( midi < 0 || midi > 127 )); then
  exit 0
fi

wav="$cache/${midi}.wav"
if [[ ! -f "$wav" ]]; then
  "$python_bin" "$synth" --midi "$midi" --cache "$cache" >/dev/null 2>&1 || exit 0
fi
[[ -f "$wav" ]] || exit 0
[[ -n "$play_bin" ]] || exit 0

if [[ "$play_bin" == "/usr/bin/pw-play" ]]; then
  "$play_bin" --volume 0.58 --latency 20ms "$wav" >/dev/null 2>&1 &
else
  "$play_bin" "$wav" >/dev/null 2>&1 &
fi
disown $! >/dev/null 2>&1 || true
exit 0
