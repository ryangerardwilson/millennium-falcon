# Proposal: wire-c3po-ast-hooks

## Why

In `super` sessions (and bare `agy`, `grok`, `claude`, or `codex` runs outside confined `k2so` worktrees), none of the four agents currently have a global `PreToolUse` hook running `c3po ast hook`, and `~/.agents/AGENTS.md` does not carry the `c3po ast` instruction block. As a result, `agy` and `grok` edit enforced repositories directly without hash checks or complexity gates.

## What Changes

- Add `tool.EnsureC3poAstHooks(home, names)` in `internal/tool/c3po_hooks.go`: when `~/.local/bin/c3po` exists, registers the `c3po ast hook` `PreToolUse` hook across all four tools and ensures `~/.agents/AGENTS.md` contains the managed `c3po ast` block:
  - Grok: `[[hooks.PreToolUse]]` in `~/.grok/config.toml`
  - Claude: `hooks.PreToolUse` in `~/.claude/settings.json` (preserving `SessionEnd` and sibling hooks)
  - Codex: `hooks.PreToolUse` in `~/.codex/hooks.json`
  - Antigravity (`agy`): `c3po-ast.PreToolUse` in `~/.gemini/config/hooks.json`
  - Shared global instructions: managed `<!-- rgw-ast:begin --> ... <!-- rgw-ast:end -->` block in `~/.agents/AGENTS.md`
- Invoke `EnsureC3poAstHooks` from `tesseract tool apply` and `tesseract apply desktop` (no-op when `~/.local/bin/c3po` is absent).

## Non-goals

- Removing or altering sibling hooks (such as Claude's `SessionEnd` hook) or existing user instructions in `~/.agents/AGENTS.md`.

## Affected Capabilities

- `agent-tools`
