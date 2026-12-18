# piano-scales

An [Omarchy](https://omarchy.org/) shell plugin: a fullscreen piano-scale
dashboard with conventional right- and left-hand fingerings and Acoustic Grand
playback.

Plugin id: `piano-scales`
Display name: Piano Scales

![Piano Scales overlay](preview.png)

## Install

```bash
omarchy plugin add https://github.com/ryangerardwilson/piano-scales.git --enable
```

That clones the plugin into `~/.config/omarchy/plugins/piano-scales/` and enables
the overlay. It does not add a top-bar button.

For sampled piano (recommended):

```bash
omarchy pkg add fluidsynth soundfont-fluid
```

Without those packages the plugin still works, using a hammered additive
fallback instead of FluidR3 Acoustic Grand.

## Use

```bash
omarchy-shell shell summon piano-scales '{}'
```

From a Hyprland bind:

```bash
omarchy-shell shell toggle piano-scales '{}'
```

| Key | Action |
| --- | --- |
| Space | Play / pause the fingering |
| H / L | Change tonic |
| J / K | Change scale |
| Tab | RH / LH / both |
| M | Mute |
| Esc or Q | Close |

## Maintain

On this machine, `~/.config/omarchy/plugins/piano-scales` is a symlink to this
directory. Edit these files, then reload the shell:

```bash
omarchy-shell shell rescanPlugins
```

Do not run `omarchy plugin update piano-scales` here. That command only
fast-forwards a separate git checkout, and this directory is not one.

Verify before publishing:

```bash
omarchy plugin validate .
bash tests/run.sh
```

## Remove

```bash
omarchy plugin remove piano-scales
```

## Layout

| File | Role |
| --- | --- |
| `manifest.json` | Omarchy plugin contract |
| `Overlay.qml` | Fullscreen scale dashboard |
| `PianoKeyboard.qml` | Keyboard + sliding finger guides |
| `scales.json` | Conventional two-octave fingerings |
| `play-note.sh` | Fire-and-forget note player |
| `synth-note.py` | Acoustic Grand cache / additive fallback |
