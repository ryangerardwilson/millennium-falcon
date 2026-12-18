# alto-singer

An [Omarchy](https://omarchy.org/) shell plugin: alto-range singing
practice with 5-note scales, full scales, and arpeggios. Notes play as
Acoustic Grand so a singer can match pitch.

Plugin id: `alto-singer`
Display name: Alto Singer

The keyboard is the full alto range F3–F5. 5-NOTE is the five-finger pentachord (C D E F G in C) with RH 1-2-3-4-5-4-3-2-1. Full scales and arpeggios walk the tessitura. Keys show conventional RH/LH fingerings.

## Install

```bash
omarchy plugin add https://github.com/ryangerardwilson/alto-singer.git --enable
```

That clones the plugin into `~/.config/omarchy/plugins/alto-singer/` and enables
the overlay. It does not add a top-bar button.

For sampled piano (recommended):

```bash
omarchy pkg add fluidsynth soundfont-fluid
```

Without those packages the plugin still works, using a hammered additive
fallback instead of FluidR3 Acoustic Grand.

## Use

```bash
omarchy-shell shell summon alto-singer '{}'
```

From a Hyprland bind:

```bash
omarchy-shell shell toggle alto-singer '{}'
```

| Key | Action |
| --- | --- |
| Space | Play / pause |
| Tab | RH / LH / both fingerings |
| N | 5-note / scale / arpeggio |
| J / K | Pattern inside the mode (major, minor, 7th) |
| H / L | Change tonic |
| - / + | Slower / faster |
| M | Mute |
| Esc or Q | Close |

## Maintain

On this machine, `~/.config/omarchy/plugins/alto-singer` is a symlink to this
directory. Edit these files, then reload the shell:

```bash
omarchy-shell shell rescanPlugins
```

Do not run `omarchy plugin update alto-singer` here. That command only
fast-forwards a separate git checkout, and this directory is not one.

Verify before publishing:

```bash
omarchy plugin validate .
bash tests/run.sh
```

## Remove

```bash
omarchy plugin remove alto-singer
```
