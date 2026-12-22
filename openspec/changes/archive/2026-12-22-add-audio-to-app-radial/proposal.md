# Proposal: Add Audio (`omarchy.audio`) to Super+A app radial

## Why
Omarchy 4.6.0 ships a built-in Quickshell audio panel (`omarchy.audio`) for volume, output/input device switching, and per-app mixing. Adding `Audio` to the `Super+A` apps radial (`desktop/quickshell/omarchy-launcher/apps.json`) alongside `Wifi` and `Bluetooth` gives one-key access to Omarchy's default audio manager.

## What Changes
- Add an `Audio` entry to `desktop/quickshell/omarchy-launcher/apps.json` (rendered as `AUDIO` by `OrbitTile.qml`) executing `omarchy-shell shell summon omarchy.audio '{}'`.
- Add a test verifying `apps.json` contains `Audio` targeting `omarchy.audio`.
