# Design: Audio entry in Super+A app radial

- Follows the exact pattern of `Wifi` (`omarchy.network`) and `Bluetooth` (`omarchy.bluetooth`) in `desktop/quickshell/omarchy-launcher/apps.json`:
  - `"name": "Audio"` (displayed uppercase as `AUDIO` by `OrbitTile.qml`)
  - `"exec": "omarchy-shell shell summon omarchy.audio '{}'"`
  - `"color": "#a7f3d0"`
  - `"tags": "audio sound volume output speaker headphones mixer pipewire omarchy quattro shell"`
- Requires `omarchy.audio` to be placed/enabled on the Omarchy bar (`omarchy bar put omarchy.audio`) so `omarchy-shell shell summon omarchy.audio '{}'` opens the live panel.
