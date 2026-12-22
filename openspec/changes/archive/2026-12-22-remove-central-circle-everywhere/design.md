# Design: remove-central-circle-everywhere

- `TesseractField.qml`: remove `nucleusRatio`, `nucleusGlowSprite`, the `Item { id: nucleus ... }` dark-glass circle, and its `step()` transform updates; scale the soft ambient `coreBloom` directly from `side` (`side * (0.24 + 0.03 * breath + 0.04 * st.swell + 0.22 * kick) / 100`).
- `omarchy-launcher/shell.qml`: remove `panel.nucleusRadius`, `MusicaNucleus { id: radialNucleus ... }`, and the two split `tmux` text blocks anchored above/below `radialNucleus`; make `centerStack` visible for `!root.radialHidden` (all radial views including `tmux`) with `textFormat: Text.PlainText`.
- Copy the updated `TesseractField.qml` identically across `omarchy-screensaver`, `musica-underlay`, and `omarchy-launcher`.
