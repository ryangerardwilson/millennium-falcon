# Design

## Look

Grok uses the terminal palette, so the tesseract terminal colors show through. Antigravity `colorScheme` `terminal` does the same. `altScreenMode` `always` is the Omarchy Antigravity default and stays owned so apply can put it back.

Claude `theme` `dark` and `tui` `fullscreen` are already the recorded look. This change does not replace them.

## Permissions

Antigravity `toolPermission` `always-proceed` runs commands, web requests, and MCP tools without prompting unless an ask or deny rule matches. `artifactReviewPolicy` `always-proceed` does not wait for artifact review.

Claude `permissions.defaultMode` `bypassPermissions` and `skipDangerousModePermissionPrompt` `true` are the full permission mode. Apply changes only `defaultMode` inside `permissions` and leaves the allow list and every other key in place.

## Missing Antigravity file

A machine without Antigravity has no settings file. Snapshot and apply with no tool name skip Antigravity in that case and say so on stderr. Naming Antigravity when the file is missing fails and writes nothing.

## Rollback

Restore the previous tool commands. The new rows can stay in the record; an older binary ignores an unknown tool name only if it never lists it. After rollback, Antigravity and Claude keep the last written settings until those files are edited.
