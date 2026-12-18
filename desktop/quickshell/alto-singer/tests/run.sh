#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
fail() { printf 'FAIL: %s\n' "$*" >&2; exit 1; }

command -v omarchy-plugin-validate >/dev/null || fail "omarchy-plugin-validate is not on PATH"
stage="$(mktemp -d "${TMPDIR:-/tmp}/alto-singer-validate.XXXXXX")"
rsync -a --exclude node_modules --exclude .git "$ROOT"/ "$stage"/
omarchy plugin validate "$stage" || fail "omarchy plugin validate rejected the plugin folder"
rm -rf -- "$stage"

jq -e '
  .schemaVersion == 1 and
  .id == "alto-singer" and
  .name == "Alto Singer" and
  (.kinds == ["overlay"]) and
  .entryPoints.overlay == "Overlay.qml" and
  (.entryPoints | has("barWidget") | not) and
  (.barWidget | not)
' "$ROOT/manifest.json" >/dev/null || fail "manifest.json lost the overlay-only contract"
[[ ! -e "$ROOT/BarWidget.qml" ]] || fail "BarWidget.qml is still in the plugin"
rg -F 'text: "ALTO"' "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer brands Alto Singer"
rg -F 'WlrLayershell.namespace: "alto-singer"' "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer uses the alto-singer namespace"
rg -F "exercises.json" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer loads exercises.json"
rg -F "function open(" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer exposes open()"
rg -F "function dismiss(" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer dismisses through the shell"
rg -F "/usr/bin/bash" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer launches play-note.sh through bash"
rg -F "function cycleTempo" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer exposes cycleTempo"
rg -F "Qt.Key_Equal" "$ROOT/Overlay.qml" >/dev/null || fail "equals/plus no longer speeds playback"
rg -F "Qt.Key_Minus" "$ROOT/Overlay.qml" >/dev/null || fail "minus no longer slows playback"
rg -F "interval: root.playInterval" "$ROOT/Overlay.qml" >/dev/null || fail "the play timer is no longer bound to tempo"
rg -F "1400, 1100, 850, 650, 500, 380" "$ROOT/Overlay.qml" >/dev/null || fail "tempo steps drifted from a singable default"
rg -F "id: modeRow" "$ROOT/Overlay.qml" >/dev/null || fail "mode pills are missing"
rg -F "function cycleHand" "$ROOT/Overlay.qml" >/dev/null || fail "Tab no longer cycles RH/LH fingerings"
rg -F "function fingerFor" "$ROOT/Overlay.qml" >/dev/null || fail "Overlay.qml no longer shows scale fingerings"
rg -F ".rh || \"\"" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "keys no longer show RH finger numbers from exercises.json"
rg -F ".lh || \"\"" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "keys no longer show LH finger numbers from exercises.json"
rg -F "readonly property int startMidi: 53" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "the keyboard no longer starts at F3"
rg -F "readonly property int endMidi: 77" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "the keyboard no longer ends at F5"
rg -F "readonly property var activeStep:" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "the current key is cached and stays lit after the tonic changes"
rg -F "piano.activeStep =" "$ROOT/PianoKeyboard.qml" >/dev/null && fail "the current key is still assigned instead of derived from steps"
rg -F "ShellRoot" "$ROOT/Overlay.qml" >/dev/null && fail "Overlay.qml still uses a standalone ShellRoot"
rg -F "FluidR3_GM.sf2" "$ROOT/synth-note.py" >/dev/null || fail "synth-note.py no longer uses FluidR3 Acoustic Grand"

[[ -x "$ROOT/play-note.sh" ]] || fail "play-note.sh is not executable"
bash -n "$ROOT/play-note.sh" || fail "play-note.sh has invalid shell syntax"
[[ -x "$ROOT/synth-note.py" ]] || fail "synth-note.py is not executable"

python3 - "$ROOT/exercises.json" <<'PY'
import json, sys
data = json.load(open(sys.argv[1]))
assert [m["id"] for m in data["modes"]] == ["five-note", "scale", "arpeggio"]
ids = [t["id"] for t in data["types"]]
assert ids == [
    "five-major", "five-minor", "major", "natural-minor",
    "arp-major", "arp-minor", "arp-dom7",
]
assert len(data["keys"]) == 12
low, high = data["range"]["lowMidi"], data["range"]["highMidi"]
assert low == 53 and high == 77
for scale in data["types"]:
    assert scale["mode"] in ("five-note", "scale", "arpeggio")
    for key_id, entry in scale["keys"].items():
        n = len(entry["names"])
        if not (n == len(entry["offsets"]) == len(entry["degrees"]) == len(entry["midis"]) == len(entry["rh"]) == len(entry["lh"])):
            raise SystemExit(f"{scale['id']} {key_id} array length mismatch")
        if any(m < low or m > high for m in entry["midis"]):
            raise SystemExit(f"{scale['id']} {key_id} leaves F3–F5")
        if not all(1 <= f <= 5 for f in entry["rh"] + entry["lh"]):
            raise SystemExit(f"{scale['id']} {key_id} has a non-piano finger number")
c5 = data["types"][0]["keys"]["C"]
assert c5["midis"] == [60, 62, 64, 65, 67], c5["midis"]
assert c5["names"] == ["C", "D", "E", "F", "G"], c5["names"]
assert c5["rh"] == [1, 2, 3, 4, 5], c5["rh"]
assert c5["lh"] == [5, 4, 3, 2, 1], c5["lh"]
assert 53 not in c5["midis"]
assert c5["rh"] + c5["rh"][-2::-1] == [1, 2, 3, 4, 5, 4, 3, 2, 1]
for t in data["types"]:
    if not t["id"].startswith("five"):
        continue
    for key_id, entry in t["keys"].items():
        if entry["rh"] != [1, 2, 3, 4, 5] or entry["lh"] != [5, 4, 3, 2, 1]:
            raise SystemExit(f"{t['id']} {key_id} is not five-finger 12345/54321")
        if len(entry["midis"]) != 5:
            raise SystemExit(f"{t['id']} {key_id} is not a 5-note pentachord")
cmaj = data["types"][2]["keys"]["C"]
assert cmaj["midis"][0] == 53 and cmaj["midis"][-1] == 77
assert cmaj["rh"][cmaj["midis"].index(53)] == 1
assert cmaj["rh"][cmaj["midis"].index(60)] == 1
assert cmaj["lh"][cmaj["midis"].index(60)] == 1
fmaj = data["types"][2]["keys"]["F"]
assert fmaj["rh"][0] == 1 and fmaj["lh"][0] == 5
assert fmaj["rh"][-1] == 4 and fmaj["lh"][-1] == 1
ab = data["types"][2]["keys"]["Ab"]["rh"]
assert all(a != b for a, b in zip(ab, ab[1:])), ab
carp = data["types"][4]["keys"]["C"]
assert carp["rh"][0] == 3 and carp["lh"][0] == 2
farp = data["types"][4]["keys"]["F"]
assert farp["rh"] == [1, 2, 3, 1, 2, 3, 5], farp["rh"]
assert farp["lh"] == [5, 4, 2, 1, 4, 2, 1], farp["lh"]
for key_id in ("F#", "G", "Ab", "A"):
    for type_i in (4, 5):
        arp = data["types"][type_i]["keys"][key_id]
        if arp["rh"][0] != 1 or arp["lh"][0] != 5:
            raise SystemExit(f"{data['types'][type_i]['id']} {key_id} arpeggio does not start 1/5")
PY
rg -F "function midiOf" "$ROOT/PianoKeyboard.qml" >/dev/null || fail "the keyboard no longer lights keys from stored MIDI"

tone_dir="$(mktemp -d "${TMPDIR:-/tmp}/alto-singer-test.XXXXXX")"
/usr/bin/python3 "$ROOT/synth-note.py" --midi 60 --cache "$tone_dir" || fail "synth-note.py could not render MIDI 60"
[[ -s "$tone_dir/60.wav" ]] || fail "synth-note.py did not write a wav for MIDI 60"
if ! timeout 1 env XDG_CACHE_HOME="$tone_dir" "$ROOT/play-note.sh" 60; then
  fail "play-note.sh blocked or failed for MIDI 60"
fi
rm -rf -- "$tone_dir"

printf 'PASS: alto-singer plugin contract holds\n'
