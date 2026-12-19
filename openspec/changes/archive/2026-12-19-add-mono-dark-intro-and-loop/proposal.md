## Why

Omarchy 4.6 plays a still background's intro at login and on a background change, then a loop in the still's place while the machine is plugged in. The Tesseract theme ships only `backgrounds/0-mono-dark.png`, so the live desktop stays a still while the stock themes move.

## What Changes

- The Tesseract theme ships `backgrounds/intros/0-mono-dark.mp4` and `backgrounds/loops/0-mono-dark.mp4`, drawn from the Mono Dark mark: a black field and the same dim grey cross.
- The intro reveals that mark and ends on the still. The loop is a quiet breath of the same mark, silent, and seamless.
- `theme/README.md` names the two files.

## Non-goals

- No change to the still, the palette, Alacritty, or `apply theme`.
- No extra stills, and no video used as the background itself.
- No change to icon colors, glass, or keyboard lighting.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `desktop`: the shipped Tesseract theme includes the Mono Dark intro and loop.

## Impact

- Theme files under `theme/backgrounds/`.
- Version: 4.2.0, new theme files an existing caller does not have to read.
