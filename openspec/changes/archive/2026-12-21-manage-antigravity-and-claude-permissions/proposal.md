# Let tesseract own Antigravity and Claude appearance and full permission mode

## Why

Antigravity and Claude Code still ask for permission on ordinary actions, and Antigravity's look is not in the tool record. Grok already follows the terminal palette through `theme = terminal` and `terminal_theme = true`, which is the tesseract dark terminal. Antigravity's matching setting is `colorScheme = terminal`. Claude already has `theme = dark` and `tui = fullscreen` in the record, and those stay.

## What Changes

- `tesseract tool` owns Antigravity keys in `~/.gemini/antigravity-cli/settings.json`: `colorScheme`, `altScreenMode`, `toolPermission`, and `artifactReviewPolicy`.
- The recorded Antigravity look is `colorScheme` `terminal` and `altScreenMode` `always`.
- The recorded Antigravity permission mode is `toolPermission` `always-proceed` and `artifactReviewPolicy` `always-proceed`.
- `tesseract tool` also owns Claude `permissions.defaultMode` and `skipDangerousModePermissionPrompt`. The recorded values are `bypassPermissions` and `true`.
- Claude `theme` and `tui` stay owned and unchanged.
- Snapshot or apply with no tool name covers Grok, Claude, Codex, and Antigravity. A missing Antigravity settings file is skipped when no tool is named, and fails when Antigravity is named.
- Version: 8.1.0.

## Impact

Capability: agent-tools. The tool record gains Antigravity rows and two Claude permission rows. Apply still leaves every other byte of each settings file unchanged. Omarchy is not called.
