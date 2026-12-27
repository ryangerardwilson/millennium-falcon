package bootstrap

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const astBlockBegin = "<!-- rgw-ast:begin -->"
const astBlockEnd = "<!-- rgw-ast:end -->"

const agentsASTBlock = `<!-- rgw-ast:begin -->
# mf r2d2 ast boundary

Run ` + "`mf r2d2 ast status --json`" + ` before the first edit in a repository. When it reports
` + "`\"enforced\": true`" + `, the ` + "`mf r2d2 ast hook`" + ` PreToolUse hook enforces the rules below. Every
change is checked against the file's hash, so concurrent agents and stale context
cannot silently overwrite a file.

- **Trace** code before editing it: ` + "`mf r2d2 ast callers|callees|impact <symbol>`" + `, then
  ` + "`map`" + ` and ` + "`show`" + `. ` + "`search`" + ` is for a literal you already know. ` + "`mf r2d2 ast help callers`" + `
  explains confidence levels and partial results.
- **Read** with ` + "`mf r2d2 ast read <file> --lines A-B`" + ` (or a host Read, ` + "`limit`" + ` <= ` + "`max_read_lines`" + `);
  its ` + "`sha256 <hex>`" + ` header is the next ` + "`--expect-hash`" + `. ` + "`mf r2d2 ast hash <file>`" + ` prints it too.
- **Edit** with ` + "`mf r2d2 ast patch <file> --expect-hash <sha> --old <text> --new <text>`" + `, or with
  ` + "`--old-file <f>`" + `, ` + "`--new-file <f>`" + `, ` + "`--stdin`" + ` (quote the heredoc: ` + "`<<'EOF'`" + `). Each patch prints the
  next hash. Relative paths start at the git root. Plain patch is byte-exact; ` + "`gofmt -w`" + ` is denied.
  To format or edit several files: ` + "`mf r2d2 ast apply --from-file <manifest.json|git diff>`" + `.
  Go, TypeScript, and Python (` + "`.go` `.ts` `.tsx` `.py`" + `) are refused at ` + "`max_cc`" + ` or above
  on create, patch, apply, append, and a new-file Write. A function already over that line stays
  editable (default 30). Unparsed Go is refused. ` + "`mf r2d2 ast gap`" + ` lists them.
- **Create** with a host Write to a new path, or ` + "`mf r2d2 ast create <file> --expect-absent --stdin`" + `.
- **Move** with ` + "`mf r2d2 ast move <src> <dst> --expect-hash <sha>`" + `; **delete** with
  ` + "`mf r2d2 ast delete <file> --expect-hash <sha>`" + `.
- **Generators** listed in ` + "`generators.allow`" + ` (for example ` + "`openspec new|archive`" + `) run as
  ` + "`mf r2d2 ast exec -- <command>`" + `.
- A denied tool call's reason names the exact command to run instead.

Unenforced repositories use normal tools. Policy is global
(` + "`~/.mf/config/bots/r2d2/config.yaml`" + `). A nested AGENTS.md does not need to repeat this block.
<!-- rgw-ast:end -->`

func wireHarnesses(home, mfBin string, rep *Report) {
	hookCmd := mfBin + " r2d2 ast hook"

	if changed, err := ensureAgentsMD(filepath.Join(home, ".agents", "AGENTS.md")); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("AGENTS.md: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated ~/.agents/AGENTS.md")
	}

	wireGemini(home, mfBin, hookCmd, rep)
	wireClaude(home, mfBin, hookCmd, rep)
	wireCodex(home, mfBin, hookCmd, rep)
	wireGrok(home, mfBin, hookCmd, rep)
	wireMise(home, rep)
}

func wireGemini(home, mfBin, hookCmd string, rep *Report) {
	dir := filepath.Join(home, ".gemini", "config")
	mcpPath := filepath.Join(dir, "mcp_config.json")
	if changed, err := ensureJSONMCP(mcpPath, mfBin, true); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("gemini mcp: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+mcpPath)
	}
	hooksPath := filepath.Join(dir, "hooks.json")
	if changed, err := ensureGeminiHooks(hooksPath, hookCmd); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("gemini hooks: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+hooksPath)
	}
}

func wireClaude(home, mfBin, hookCmd string, rep *Report) {
	claudeDir := filepath.Join(home, ".claude")
	claudeJSON := filepath.Join(home, ".claude.json")
	if !dirExists(claudeDir) && !fileExists(claudeJSON) {
		return
	}
	if changed, err := ensureJSONMCP(claudeJSON, mfBin, false); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("claude mcp: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+claudeJSON)
	}
	settingsPath := filepath.Join(claudeDir, "settings.json")
	if changed, err := ensureStandardHooks(settingsPath, hookCmd); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("claude hooks: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+settingsPath)
	}
}

func wireCodex(home, mfBin, hookCmd string, rep *Report) {
	codexDir := filepath.Join(home, ".codex")
	if !dirExists(codexDir) {
		return
	}
	cfgPath := filepath.Join(codexDir, "config.toml")
	if changed, err := ensureTOMLMCP(cfgPath, mfBin, false); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("codex mcp: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+cfgPath)
	}
	hooksPath := filepath.Join(codexDir, "hooks.json")
	if changed, err := ensureStandardHooks(hooksPath, hookCmd); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("codex hooks: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+hooksPath)
	}
}

func wireGrok(home, mfBin, hookCmd string, rep *Report) {
	grokDir := filepath.Join(home, ".grok")
	if !dirExists(grokDir) {
		return
	}
	cfgPath := filepath.Join(grokDir, "config.toml")
	if changed, err := ensureTOMLMCP(cfgPath, mfBin, true); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("grok mcp: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+cfgPath)
	}
	if changed, err := ensureGrokHook(cfgPath, hookCmd); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("grok hook: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+cfgPath)
	}
}

func ensureAgentsMD(path string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	text := string(raw)
	if strings.Contains(text, agentsASTBlock) {
		return false, nil
	}
	var next string
	start := strings.Index(text, astBlockBegin)
	end := strings.Index(text, astBlockEnd)
	if start >= 0 && end > start {
		next = text[:start] + agentsASTBlock + text[end+len(astBlockEnd):]
	} else if strings.TrimSpace(text) == "" {
		next = agentsASTBlock + "\n"
	} else {
		next = strings.TrimRight(text, "\n") + "\n\n" + agentsASTBlock + "\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

func readJSONObject(path string) (map[string]any, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]any{}, nil
	}
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(string(raw)) == "" {
		return map[string]any{}, nil
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		return nil, err
	}
	if doc == nil {
		doc = map[string]any{}
	}
	return doc, nil
}

func writeJSONObject(path string, doc map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	body, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(body, '\n'), 0o644)
}

func ensureJSONMCP(path, mfBin string, withDisabled bool) (bool, error) {
	doc, err := readJSONObject(path)
	if err != nil {
		return false, err
	}
	servers, _ := doc["mcpServers"].(map[string]any)
	if servers == nil {
		servers = map[string]any{}
	}
	if existing, ok := servers["l337"].(map[string]any); ok {
		if existing["command"] == mfBin && jsonArgsEqual(existing["args"], []string{"l337", "mcp"}) {
			return false, nil
		}
	}
	entry := map[string]any{
		"command": mfBin,
		"args":    []string{"l337", "mcp"},
	}
	if withDisabled {
		entry["disabled"] = false
	}
	servers["l337"] = entry
	doc["mcpServers"] = servers
	return true, writeJSONObject(path, doc)
}

func jsonArgsEqual(raw any, want []string) bool {
	list, ok := raw.([]any)
	if !ok || len(list) != len(want) {
		return false
	}
	for i, w := range want {
		s, ok := list[i].(string)
		if !ok || s != w {
			return false
		}
	}
	return true
}

func ensureGeminiHooks(path, hookCmd string) (bool, error) {
	doc, err := readJSONObject(path)
	if err != nil {
		return false, err
	}
	if raw, _ := json.Marshal(doc); strings.Contains(string(raw), hookCmd) {
		return false, nil
	}
	doc["c3po-ast"] = map[string]any{
		"PreToolUse": []any{
			map[string]any{
				"matcher": "edit_file|write_file|read_file|run_command",
				"hooks": []any{
					map[string]any{"type": "command", "command": hookCmd, "timeout": 15},
				},
			},
		},
	}
	return true, writeJSONObject(path, doc)
}

func ensureStandardHooks(path, hookCmd string) (bool, error) {
	doc, err := readJSONObject(path)
	if err != nil {
		return false, err
	}
	if raw, _ := json.Marshal(doc); strings.Contains(string(raw), hookCmd) {
		return false, nil
	}
	hooksMap, _ := doc["hooks"].(map[string]any)
	if hooksMap == nil {
		hooksMap = map[string]any{}
	}
	hooksMap["PreToolUse"] = []any{
		map[string]any{
			"matcher": "*",
			"hooks": []any{
				map[string]any{"type": "command", "command": hookCmd, "timeout": 15},
			},
		},
	}
	doc["hooks"] = hooksMap
	return true, writeJSONObject(path, doc)
}

func ensureTOMLMCP(path, mfBin string, withEnabled bool) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	text := string(raw)
	if strings.Contains(text, "[mcp_servers.l337]") {
		return false, nil
	}
	block := fmt.Sprintf("[mcp_servers.l337]\ncommand = %q\nargs = [\"l337\", \"mcp\"]\n", mfBin)
	if withEnabled {
		block += "enabled = true\n"
	}
	next := appendTOMLBlock(text, block)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

func ensureGrokHook(path, hookCmd string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	text := string(raw)
	if strings.Contains(text, hookCmd) {
		return false, nil
	}
	block := fmt.Sprintf("[[hooks.PreToolUse]]\nmatcher = \"*\"\n\n[[hooks.PreToolUse.hooks]]\ntype = \"command\"\ncommand = %q\ntimeout = 15\n", hookCmd)
	next := appendTOMLBlock(text, block)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

func appendTOMLBlock(text, block string) string {
	if strings.TrimSpace(text) == "" {
		return block
	}
	return strings.TrimRight(text, "\n") + "\n\n" + block
}

func wireMise(home string, rep *Report) {
	cfgPath := filepath.Join(home, ".config", "mise", "config.toml")
	roots := []string{
		filepath.Join(home, ".local", "state", "c3po", "harness", "sessions"),
		filepath.Join(home, ".local", "state", "k2so", "harness", "sessions"),
		filepath.Join(home, ".mf", "state", "k2so", "harness", "sessions"),
	}
	if changed, err := ensureMiseTrustedConfigPaths(cfgPath, roots); err != nil {
		rep.Warnings = append(rep.Warnings, fmt.Sprintf("mise trust: %v", err))
	} else if changed {
		rep.Actions = append(rep.Actions, "harness: updated "+cfgPath)
	}
}

func ensureMiseTrustedConfigPaths(path string, roots []string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	text := string(raw)
	missing := missingStrings(text, roots)
	if len(missing) == 0 {
		return false, nil
	}
	next := upsertMiseTrustedPaths(text, roots)
	if next == text {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, []byte(next), 0o644)
}

func missingStrings(haystack string, items []string) []string {
	var out []string
	for _, item := range items {
		if !strings.Contains(haystack, item) {
			out = append(out, item)
		}
	}
	return out
}

func upsertMiseTrustedPaths(text string, roots []string) string {
	lines := strings.Split(text, "\n")
	settingsIdx := -1
	keyIdx := -1
	inSettings := false
	for i, line := range lines {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
			inSettings = trimmed == "[settings]"
			if inSettings && settingsIdx < 0 {
				settingsIdx = i
			}
			continue
		}
		if inSettings && strings.HasPrefix(trimmed, "trusted_config_paths") && strings.Contains(trimmed, "=") {
			keyIdx = i
			break
		}
	}
	if keyIdx >= 0 {
		existing := parseTOMLStringList(lines[keyIdx])
		merged := mergeUnique(existing, roots)
		lines[keyIdx] = "trusted_config_paths = " + formatTOMLStringList(merged)
		return strings.Join(lines, "\n")
	}
	entry := "trusted_config_paths = " + formatTOMLStringList(roots)
	if settingsIdx >= 0 {
		out := append([]string{}, lines[:settingsIdx+1]...)
		out = append(out, entry)
		out = append(out, lines[settingsIdx+1:]...)
		return strings.Join(out, "\n")
	}
	return appendTOMLBlock(text, "[settings]\n"+entry+"\n")
}

func parseTOMLStringList(line string) []string {
	_, rhs, ok := strings.Cut(line, "=")
	if !ok {
		return nil
	}
	rhs = strings.TrimSpace(rhs)
	rhs = strings.TrimPrefix(rhs, "[")
	rhs = strings.TrimSuffix(rhs, "]")
	var out []string
	for _, part := range strings.Split(rhs, ",") {
		item := strings.Trim(strings.TrimSpace(part), `"'`)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func mergeUnique(base, extra []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, s := range append(append([]string{}, base...), extra...) {
		if !seen[s] {
			seen[s] = true
			out = append(out, s)
		}
	}
	return out
}

func formatTOMLStringList(items []string) string {
	quoted := make([]string, len(items))
	for i, s := range items {
		quoted[i] = fmt.Sprintf("%q", s)
	}
	return "[" + strings.Join(quoted, ", ") + "]"
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
