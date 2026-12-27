package release

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	coreconfig "github.com/ryangerardwilson/millennium-falcon/internal/core/config"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/paths"
)

// Editorial holds the user-editable Markdown prompts that steer C-3PO's voice,
// story selection, essay structure, and privacy/redaction rules.
type Editorial struct {
	Dir       string
	Voice     string
	Selector  string
	Structure string
	Redaction string
	Examples  []NamedDoc
}

// NamedDoc is one optional few-shot example file from editorial/examples/*.md.
type NamedDoc struct {
	Name    string
	Content string
}

// ResolveEditorialDir returns the effective directory for editorial prompts.
func ResolveEditorialDir(layout paths.Layout, cfg coreconfig.C3POReleaseNotesConfig) string {
	dir := strings.TrimSpace(cfg.EditorialDir)
	if dir == "" {
		return filepath.Join(layout.ConfigDir(), "bots", "c3po", "editorial")
	}
	if strings.HasPrefix(dir, "~/") {
		return filepath.Join(layout.Home, dir[2:])
	}
	return dir
}

// EnsureEditorialDefaults creates the editorial directory and seeds any missing
// Markdown prompt files without overwriting existing user customizations.
func EnsureEditorialDefaults(dir string) ([]string, error) {
	if err := os.MkdirAll(filepath.Join(dir, "examples"), 0o755); err != nil {
		return nil, fmt.Errorf("create editorial dir: %w", err)
	}
	defaults := map[string]string{
		"voice.md":     defaultVoiceMD,
		"selector.md":  defaultSelectorMD,
		"structure.md": defaultStructureMD,
		"redaction.md": defaultRedactionMD,
	}
	var created []string
	for name, body := range defaults {
		target := filepath.Join(dir, name)
		if _, err := os.Stat(target); err == nil {
			continue
		}
		if err := os.WriteFile(target, []byte(body), 0o644); err != nil {
			return created, fmt.Errorf("write %s: %w", target, err)
		}
		created = append(created, target)
	}
	sort.Strings(created)
	return created, nil
}

// LoadEditorial reads the editable Markdown prompt files from dir.
func LoadEditorial(dir string) (Editorial, error) {
	ed := Editorial{Dir: dir}
	var err error
	if ed.Voice, err = readRequired(filepath.Join(dir, "voice.md"), defaultVoiceMD); err != nil {
		return Editorial{}, err
	}
	if ed.Selector, err = readRequired(filepath.Join(dir, "selector.md"), defaultSelectorMD); err != nil {
		return Editorial{}, err
	}
	if ed.Structure, err = readRequired(filepath.Join(dir, "structure.md"), defaultStructureMD); err != nil {
		return Editorial{}, err
	}
	if ed.Redaction, err = readRequired(filepath.Join(dir, "redaction.md"), defaultRedactionMD); err != nil {
		return Editorial{}, err
	}
	entries, err := os.ReadDir(filepath.Join(dir, "examples"))
	if err == nil {
		sort.Slice(entries, func(i, j int) bool { return entries[i].Name() < entries[j].Name() })
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".md") {
				continue
			}
			raw, rerr := os.ReadFile(filepath.Join(dir, "examples", e.Name()))
			if rerr != nil {
				continue
			}
			if trimmed := strings.TrimSpace(string(raw)); trimmed != "" {
				ed.Examples = append(ed.Examples, NamedDoc{Name: e.Name(), Content: trimmed})
			}
		}
	}
	return ed, nil
}

func readRequired(path, fallback string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return strings.TrimSpace(fallback), nil
		}
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	text := strings.TrimSpace(string(raw))
	if text == "" {
		return strings.TrimSpace(fallback), nil
	}
	return text, nil
}

const defaultVoiceMD = `# Editorial Voice — Ryan Gerard Wilson's Engineering Release Notes

Write daily engineering release notes for Ryan Gerard Wilson's website (ryangerardwilson.com) in clear, plain English for external software engineers and technical readers.

## Positioning
Ryan is an agent shepherd and codebase gardener working from a bespoke Linux workstation—focused on guiding coding agents to **grow** clean, durable software with specs, guardrails, invariants, and taste, rather than churning out factory-floor code.

## Tone & Style
- Write in plain, direct, user-first English. Assume the reader has never heard of Ryan's internal project codenames (never refer to "C-3PO", "Millennium Falcon", "Holonet", "Ship's Log", "R2-D2", "K-2SO", "L3-37", or "OpenSpec" as unexplained jargon — explain concepts in plain engineering terms such as "design specs", "automated publishing pipeline", "AST guardrails", "Linux sandbox").
- First-person engineering prose grounded in the real diff and real trade-offs.
- Concrete, sharp, and technically honest. Teach a thoughtful senior engineer something genuinely useful.
- Never use generic AI-slop openings ("In today's fast-paced world", "Let's dive in", "Game-changer", "Unlocking the power of", "In conclusion").
- Prefer short, clear sentences paired with precise architectural analysis. Show the trade-offs, not just the victory lap.
`

const defaultSelectorMD = `# Story Selection Rubric

You receive a 24-hour digest of commits pushed to main (and any touched OpenSpec changes/specs), plus recent published log titles.

## Decide: publish vs skip
- Choose **"publish"** when at least one commit or cluster of commits solves a genuine engineering problem, introduces a clean boundary/invariant, refactors away accidental complexity, ships a thoughtful OpenSpec design, or demonstrates a reusable lesson about steering agents tastefully.
- Choose **"skip"** when the day only contains trivial typo fixes, dependency bumps, lockfile churn, or mechanical boilerplate with no real architectural story. Honesty beats filler.

## How to pick the story
1. Prefer commits backed by an OpenSpec proposal/design/spec — they carry explicit intent and trade-offs.
2. Prefer cohesive architectural stories (1–4 related commits) over a laundry list of unrelated changes.
3. Avoid repeating the exact angle of a recent published log title unless a clear new design shift occurred.
4. Select the exact commit SHAs that belong in today's deep dive.
`

const defaultStructureMD = `# Article Structure

Write one cohesive 600–1,100 word Markdown deep dive with:

1. **Title**: Specific, memorable, curiosity-inducing (6–12 words). No generic "Daily Release Notes" titles.
2. **Subtitle**: One crisp sentence framing the real engineering tension and outcome.
3. **The Tension (opening section)**: Start directly in the concrete problem or failure mode that forced this change.
4. **Why Factory Churn Fails Here**: Briefly explain what a naive or unguided agent patch would have done (duplicated state, leaky boundary, bolted-on hack) and why it would rot the codebase.
5. **The Structural Move**: Walk through the design elegance actually implemented — invariants, types, boundaries, state ownership, or OpenSpec design intent. Include small, clean fenced code blocks ONLY when they illuminate the mechanism (and ONLY abstracted pseudocode for private repos).
6. **What This Teaches About Growing Code With Agents**: Close with 1–2 grounded paragraphs on how specs, guardrails, or taste let agents compound quality instead of entropy.

## Formatting
- Use clean Markdown (` + "`##`" + ` headings, bullet lists where helpful, short paragraphs, fenced code blocks with language tags, occasional ` + "`>`" + ` callout quotes).
- Do NOT repeat the title as an ` + "`# H1`" + ` at the top of the body — the site template renders the title and subtitle above the body.
- Pick 2–5 lowercase tags (e.g. ` + "`architecture`" + `, ` + "`agents`" + `, ` + "`go`" + `, ` + "`invariants`" + `, ` + "`openspec`" + `, ` + "`systems`" + `).
`

const defaultRedactionMD = `# Privacy & Redaction Boundary (NON-NEGOTIABLE)

Every commit in the dossier is labeled with either **VISIBILITY: PUBLIC** or **VISIBILITY: ABSTRACT**.

## Public repositories (VISIBILITY: PUBLIC)
- You MAY name the repository, link to it, reference real packages/files, and quote real code snippets freely.
- Include the repository's ` + "`owner/repo`" + ` in the ` + "`repos`" + ` JSON array.

## Private / abstracted repositories (VISIBILITY: ABSTRACT)
- **NEVER** name the repository, organization, employer, client, internal service name, internal product name, private domain, or employee names.
- **NEVER** copy verbatim proprietary code, SQL schemas, business metrics, internal hostnames, or customer identifiers.
- **NEVER** include any abstracted repository in the ` + "`repos`" + ` JSON array (leave ` + "`repos`" + ` empty if all selected commits came from abstracted repos).
- Instead, **abstract cleanly**: teach the underlying systems problem, invariant, state boundary, or design pattern using generic architectural terms and minimal illustrative pseudocode.

## Always forbidden everywhere
- Never emit API keys, tokens, passwords, email addresses, private file paths with usernames if avoidable, or anything referencing excluded repositories.
`
