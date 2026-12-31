<!-- Exception DC-6: AGENTS.md lives at the repository root because OpenSpec and coding-agent harnesses require this exact path; remove only if those tools support docs/AGENTS.md. -->
# AGENTS.md

This tool is part of a harness for 0→1 product engineering with AI agents. Prefer the smallest system that keeps rules visible and recoverable.

<!-- OPENSPEC:START -->
# OpenSpec Instructions

These instructions are for AI assistants working in this project.

Always follow OpenSpec before coding when the request:
- Mentions planning or proposals (proposal, spec, change, plan)
- Introduces new capabilities, breaking changes, architecture shifts, or
  material performance/security work
- Sounds ambiguous and you need the authoritative spec first

**TL;DR**
- Search: `npm exec -- openspec list --specs` and `npm exec -- openspec list`
- Behavior change: create a change → write proposal/deltas/tasks →
  `npm exec -- openspec validate <id> --strict --no-interactive` → implement →
  archive
- Skip a change for: bug fixes that restore intended behavior, typos,
  formatting, non-breaking config, tests for existing behavior
- Specs are truth. Changes are proposals. Keep them in sync.
- Project context and artifact rules live in `openspec/config.yaml`.

Keep this managed block so `openspec update` can refresh the instructions.
<!-- OPENSPEC:END -->

## Spec-driven development

This repository uses OpenSpec for product and engineering intent.

| Layer | Owns | Location |
| --- | --- | --- |
| Accepted truth | Normative behavior and contracts | `openspec/specs/<capability>/spec.md` |
| Proposed truth | One reviewable behavioral change | `openspec/changes/<change-name>/` |
| Implementation | How accepted behavior works | project source |
| Product prose | Current operator contract | `README.md` |

When implementation and an accepted spec disagree, determine whether the spec
is wrong or the implementation is non-conforming. Never silently promote
current code or stale prose to product truth.

## Start here

For every non-trivial task:

1. Read `openspec/config.yaml`.
2. Run `npm exec -- openspec list --specs` and
   `npm exec -- openspec list` when repository state is not already known.
3. Load only the capabilities relevant to the task.
4. Inspect `git status --short` and preserve unrelated changes.
5. Classify the work:
   - New or changed behavior, architecture, or operations: create or continue
     one named OpenSpec change before implementation.
   - Conformance bug where an accepted requirement already says the right
     thing: cite it, fix implementation, and add a regression; do not invent a
     spec delta.
   - Typo, formatting, dead code, or internal refactor with no observable
     contract change: edit directly and verify proportionately.

## OpenSpec lifecycle

For changed intent:

1. Create a verb-led kebab-case change:
   `npm exec -- openspec new change <change-name>`.
2. Write `proposal.md` with the problem, outcome, scope, non-goals, and
   affected capabilities.
3. Add complete deltas under
   `openspec/changes/<change-name>/specs/<capability>/spec.md`.
4. Put boundaries, failure behavior, and trade-offs in `design.md`; put
   ordered, independently verifiable work in `tasks.md`.
5. Run
   `npm exec -- openspec validate <change-name> --strict --no-interactive`
   before implementation.
6. Implement tasks in order and mark a task complete only with evidence.
7. Archive after verification and keep accepted specs in sync.

Do not edit canonical specs directly to smuggle in new behavior.

## Project identity

Repository: `millennium-falcon` at `github.com/ryangerardwilson/millennium-falcon`.

Millennium Falcon (`mf`) is one Go binary housing the ship core (tmux sessions, Hyprland
space/display, Quickshell HUD, `km` sticky-keys, `powersaver`, `config`, `bootstrap`),
the operator `cockpit` (`mf cockpit` / `mf cp`), and five shipboard bots (`r2d2`, `k2so`,
`c3po`, `r3x`, `l337`), configured under `~/.mf/config/`. Session snapshots persist in
SQLite backed up through [nebula](https://github.com/ryangerardwilson/nebula) S3. The
managed tmux layer is installed under `~/.config/tmux/`.

Do not add this module to the home `go.work`. Test with `GOWORK=off go test ./...`.
Work and commit inside this Git root. Install from this checkout with
`./install.sh from "$PWD"`.

Project-local OpenSpec specs and this `AGENTS.md` outrank outside docs for
facts about this repository.

<!-- rgw-ast:begin -->
# mf r2d2 ast boundary

Run `mf r2d2 ast status --json` before the first edit in a repository. When it reports
`"enforced": true`, the `mf r2d2 ast hook` PreToolUse hook enforces the rules below. Every
change is checked against the file's hash, so concurrent agents and stale context
cannot silently overwrite a file.

- **Trace** code before editing it: `mf r2d2 ast callers|callees|impact <symbol>`, then
  `map` and `show`. `search` is for a literal you already know. `mf r2d2 ast help callers`
  explains confidence levels and partial results.
- **Read** with `mf r2d2 ast read <file> --lines A-B` (or a host Read, `limit` <= `max_read_lines`);
  its `sha256 <hex>` header is the next `--expect-hash`. `mf r2d2 ast hash <file>` prints it too.
- **Edit** with `mf r2d2 ast patch <file> --expect-hash <sha> --old <text> --new <text>`, or with
  `--old-file <f>`, `--new-file <f>`, `--stdin` (quote the heredoc: `<<'EOF'`). Each patch prints the
  next hash. Relative paths start at the git root. Plain patch is byte-exact; `gofmt -w` is denied.
  To format or edit several files: `mf r2d2 ast apply --from-file <manifest.json|git diff>`.
  Go, TypeScript, and Python (`.go` `.ts` `.tsx` `.py`) are refused at `max_cc` or above
  on create, patch, apply, append, and a new-file Write. A function already over that line stays
  editable (default 30). Unparsed Go is refused. `mf r2d2 ast gap` lists them.
- **Create** with a host Write to a new path, or `mf r2d2 ast create <file> --expect-absent --stdin`.
- **Move** with `mf r2d2 ast move <src> <dst> --expect-hash <sha>`; **delete** with
  `mf r2d2 ast delete <file> --expect-hash <sha>`.
- **Generators** listed in `generators.allow` (for example `openspec new|archive`) run as
  `mf r2d2 ast exec -- <command>`.
- A denied tool call's reason names the exact command to run instead.

Unenforced repositories use normal tools. Policy is global
(`~/.mf/config/bots/r2d2/config.yaml`). A nested AGENTS.md does not need to repeat this block.
<!-- rgw-ast:end -->
