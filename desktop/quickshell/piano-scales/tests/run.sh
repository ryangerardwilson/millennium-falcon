#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

command -v omarchy-plugin-validate >/dev/null || fail "omarchy-plugin-validate is not on PATH"
stage="$(mktemp -d "${TMPDIR:-/tmp}/piano-scales-validate.XXXXXX")"
rsync -a --exclude node_modules --exclude .git "$ROOT"/ "$stage"/
omarchy plugin validate "$stage" || fail "omarchy plugin validate rejected the plugin folder"
rm -rf -- "$stage"

jq -e '
  .schemaVersion == 1 and
  .id == "piano-scales" and
  .name == "Piano Scales" and
  (.kinds == ["overlay"]) and
  .entryPoints.overlay == "Overlay.qml" and
  (.entryPoints | has("barWidget") | not) and
  (.barWidget | not)
' "$ROOT/manifest.json" >/dev/null || fail "manifest.json lost the overlay-only contract"
[[ ! -e "$ROOT/BarWidget.qml" ]] || fail "BarWidget.qml is still in the plugin"
rg -F 'text: "PIANO"' "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer brands Piano Scales"
rg -F 'text: "MUSIC"' "$ROOT/Overlay.qml" >/dev/null && fail "Overlay.qml still brands as Music"
rg -F 'WlrLayershell.namespace: "piano-scales"' "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer uses the piano-scales namespace"
rg -F "rgw.music" "$ROOT/manifest.json" "$ROOT/Overlay.qml" >/dev/null && fail "rgw.music remains in plugin sources"
rg -F "rgw-music" "$ROOT/Overlay.qml" >/dev/null && fail "Overlay.qml still uses the rgw-music namespace"

rg -F "ShellRoot" "$ROOT/Overlay.qml" >/dev/null && fail "Overlay.qml still uses a standalone ShellRoot"
rg -F "function open(" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer exposes open()"
rg -F "function dismiss(" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer dismisses through the shell"
rg -F "pluginDir" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer resolves files from the plugin directory"
rg -F "FileView" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer loads scales.json through FileView"
rg -F "id: scalesFile" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer has the scales FileView"
rg -F "/usr/bin/bash" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer launches play-note.sh through bash"
rg -F "id: handRow" "$ROOT/Overlay.qml" >/dev/null || fail "the hand-mode row is no longer a named header slot"
rg -F "anchors.right: parent.right" "$ROOT/Overlay.qml" >/dev/null || fail "the hand-mode row is no longer pinned to the header right edge"
rg -F "return 60 + pc + Number(step.offset || 0)" "$ROOT/Overlay.qml" >/dev/null || fail "MIDI mapping drifted"
rg -F "FluidR3_GM.sf2" "$ROOT/synth-note.py" >/dev/null || fail "synth-note.py no longer uses FluidR3 Acoustic Grand"
rg -F "buf[idx] = avg" "$ROOT/synth-note.py" >/dev/null && fail "synth-note.py still uses the plucked-string model"

[[ -x "$ROOT/play-note.sh" ]] || fail "play-note.sh is not executable"
bash -n "$ROOT/play-note.sh" || fail "play-note.sh has invalid shell syntax"
[[ -x "$ROOT/synth-note.py" ]] || fail "synth-note.py is not executable"

python3 - "$ROOT/scales.json" <<'PY'
import json, sys
data = json.load(open(sys.argv[1]))
assert len(data["keys"]) == 12
assert [t["id"] for t in data["types"]] == [
    "major", "natural-minor", "harmonic-minor", "melodic-minor",
    "major-pentatonic", "minor-pentatonic", "blues", "chromatic",
]
cmaj = data["types"][0]["keys"]["C"]
assert cmaj["rh"] == [1, 2, 3, 1, 2, 3, 4, 1, 2, 3, 1, 2, 3, 4, 5]
assert cmaj["lh"] == [5, 4, 3, 2, 1, 3, 2, 1, 4, 3, 2, 1, 3, 2, 1]
for scale in data["types"]:
    for key_id, entry in scale["keys"].items():
        n = len(entry["names"])
        if not (n == len(entry["offsets"]) == len(entry["rh"]) == len(entry["lh"])):
            raise SystemExit(f"{scale['id']} {key_id} array length mismatch")
        if any(f < 1 or f > 5 for f in entry["rh"] + entry["lh"]):
            raise SystemExit(f"{scale['id']} {key_id} has a finger outside 1-5")
PY

tone_dir="$(mktemp -d "${TMPDIR:-/tmp}/piano-scales-test.XXXXXX")"
/usr/bin/python3 "$ROOT/synth-note.py" --midi 60 --cache "$tone_dir" || fail "synth-note.py could not render MIDI 60"
[[ -s "$tone_dir/60.wav" ]] || fail "synth-note.py did not write a wav for MIDI 60"
if ! timeout 1 env XDG_CACHE_HOME="$tone_dir" "$ROOT/play-note.sh" 60; then
  fail "play-note.sh blocked or failed for MIDI 60"
fi
rm -rf -- "$tone_dir"

printf 'PASS: piano-scales plugin contract holds\n'
