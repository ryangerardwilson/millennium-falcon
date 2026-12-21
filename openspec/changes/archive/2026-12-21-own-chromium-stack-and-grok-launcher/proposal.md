# Proposal: own-chromium-stack-and-grok-launcher

## Problem

Customizations above vanilla Omarchy are still split between `~/.tesseract` and
the home repository:

1. The Chromium extension, black theme extension, managed policy templates,
   launch flags, and ensure script still live in the home repository under the
   retired `rgwos` name (`Apps/rgwos-chromium-extension`,
   `~/.config/rgwos/chromium/policies/managed/`,
   `~/.local/bin/rgwos-ensure-chromium`, and tracked
   `~/.config/chromium-flags.conf`). `theme/hooks/tesseract-theme` still calls
   `~/.local/bin/rgwos-ensure-chromium`.
2. Bare `grok` on `PATH` does not resolve directly to the single Grok Build CLI
   (`~/.grok/bin/grok`) that `tesseract tool` manages. Instead,
   `~/.local/state/omarchy/agent-accounts/bin/grok` delegates to `k2so grok`,
   and `/usr/bin/grok` holds the legacy 1.0.106 CLI ahead of `~/.local/bin` in
   login shells.

## Outcome

- Tesseract owns the Chromium stack: the renamed `tesseract-chromium-extension`
  (keyboard/page-layer extension and companion `tesseract-chromium-extension Black Theme`),
  managed policy templates (`tesseract-chromium-extension.json`,
  `tesseract-extension-settings.json`, `tesseract-notifications.json`), and
  `tesseract-ensure-chromium`.
- `install.sh` and `tesseract apply desktop` (and therefore `tesseract apply rig`)
  install the extension and policy templates under `~/.tesseract/app/chromium/`
  and the ensure script at `~/.tesseract/bin/tesseract-ensure-chromium`, and
  repair `~/.config/chromium-flags.conf`, Chromium `Local State`, and managed
  policies under `/etc/chromium/policies/managed/` (removing `color.json` and
  retired `rgwos-*.json` policies).
- `theme/hooks/tesseract-theme` invokes `~/.tesseract/bin/tesseract-ensure-chromium`.
- `tesseract tool apply [grok]`, `tesseract apply desktop`, and `install.sh`
  ensure `~/.local/bin/grok` links to `~/.grok/bin/grok` and
  `~/.local/state/omarchy/agent-accounts/bin/grok` selects the Omarchy Grok
  account and directly `exec`s `~/.grok/bin/grok "$@"`, so bare `grok` always
  runs the single tesseract-managed Grok Build CLI.

## Scope

- Add `chromium/` to the tesseract repository (`chromium/extension`,
  `chromium/policies/managed`, `chromium/bin/tesseract-ensure-chromium`) and
  embed the runtime assets in `assets.go`.
- Wire Chromium installation and repair into `internal/desktop`, `install.sh`,
  and `theme/hooks/tesseract-theme`.
- Wire single-Grok launcher and account-shim ownership into `internal/tool`,
  `internal/desktop`, and `install.sh`.
- Add Go unit/installer tests and extension static/runtime tests.

## Non-goals

- Changing Chromium keyboard shortcuts, theme colors, or managed notification
  policy semantics.
- Editing `/usr/share/omarchy` or removing Arch packages (`grok-cli` stays
  outside tesseract's scope; package removal belongs to Antibloat).
- Modifying `k2so` or `c3po` repositories.

## Affected Capabilities

- `desktop`
- `agent-tools`
