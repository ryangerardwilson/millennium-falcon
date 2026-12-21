package tool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	codexHooksFile  = ".codex/hooks.json"
	agyHooksFile    = ".gemini/config/hooks.json"
	globalAgentsMD  = ".agents/AGENTS.md"
	astBlockBegin   = "<!-- rgw-ast:begin -->"
	astBlockEnd     = "<!-- rgw-ast:end -->"
	agyHookMatcher  = "edit_file|write_file|read_file|run_command"
	astHookTimeout  = 15
)

// EnsureC3poAstHooks registers the c3po ast PreToolUse hook across Grok,
// Claude, Codex, and Antigravity, and writes the managed c3po ast block into
// ~/.agents/AGENTS.md when ~/.local/bin/c3po exists.
func EnsureC3poAstHooks(home string, names []string) error {
	bin := filepath.Join(home, ".local", "bin", "c3po")
	info, err := os.Stat(bin)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("stat %s: %w", bin, err)
	}
	if info.IsDir() {
		return nil
	}
	hookCmd := bin + " ast hook"
	for _, name := range names {
		var applyErr error
		switch name {
		case "grok":
			applyErr = ensureGrokAstHook(filepath.Join(home, grokConfig), hookCmd)
		case "claude":
			applyErr = ensureStandardPreToolHook(filepath.Join(home, claudeSettings), hookCmd, false)
		case "codex":
			applyErr = ensureStandardPreToolHook(filepath.Join(home, codexHooksFile), hookCmd, true)
		case "agy":
			applyErr = ensureAgyAstHook(filepath.Join(home, agyHooksFile), hookCmd)
		}
		if applyErr != nil {
			return fmt.Errorf("%s c3po ast hook: %w", name, applyErr)
		}
	}
	return ensureGlobalAgentsBlock(home, bin)
}

func ensureGrokAstHook(path, hookCmd string) error {
	old, err := readFile(path, false)
	if err != nil || old == nil {
		return err
	}
	text := string(old)
	if strings.Contains(text, "c3po ast hook") {
		return nil
	}
	block := fmt.Sprintf("\n[[hooks.PreToolUse]]\nmatcher = \"*\"\n\n[[hooks.PreToolUse.hooks]]\ntype = \"command\"\ncommand = %s\ntimeout = %d\n",
		tomlString(hookCmd), astHookTimeout)
	if len(text) > 0 && !strings.HasSuffix(text, "\n") {
		block = "\n" + block
	}
	next := text + block
	if _, err := parseTOML(next); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return writeFile(path, []byte(next))
}

func ensureStandardPreToolHook(path, hookCmd string, createIfDirExists bool) error {
	old, err := readFile(path, false)
	if err != nil {
		return err
	}
	if old == nil {
		if !createIfDirExists {
			return nil
		}
		if _, statErr := os.Stat(filepath.Dir(path)); statErr != nil {
			return nil
		}
		old = []byte("{}\n")
	}
	root := map[string]any{}
	if trimmed := strings.TrimSpace(string(old)); trimmed != "" {
		if err := json.Unmarshal(old, &root); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	hooksObj, ok := root["hooks"].(map[string]any)
	if !ok || hooksObj == nil {
		hooksObj = map[string]any{}
	}
	preList, _ := hooksObj["PreToolUse"].([]any)
	if hasAstHookEntry(preList) {
		return nil
	}
	entry := map[string]any{
		"matcher": "*",
		"hooks": []any{
			map[string]any{
				"type":    "command",
				"command": hookCmd,
				"timeout": astHookTimeout,
			},
		},
	}
	hooksObj["PreToolUse"] = append(preList, entry)
	root["hooks"] = hooksObj
	return writeJSONIfChanged(path, old, root)
}

func ensureAgyAstHook(path, hookCmd string) error {
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	old, err := readFile(path, false)
	if err != nil {
		return err
	}
	root := map[string]any{}
	if old != nil && strings.TrimSpace(string(old)) != "" {
		if err := json.Unmarshal(old, &root); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	desired := map[string]any{
		"PreToolUse": []any{
			map[string]any{
				"matcher": agyHookMatcher,
				"hooks": []any{
					map[string]any{
						"type":    "command",
						"command": hookCmd,
						"timeout": astHookTimeout,
					},
				},
			},
		},
	}
	root["c3po-ast"] = desired
	return writeJSONIfChanged(path, old, root)
}

func hasAstHookEntry(list []any) bool {
	for _, raw := range list {
		group, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		handlers, _ := group["hooks"].([]any)
		for _, h := range handlers {
			hm, ok := h.(map[string]any)
			if !ok {
				continue
			}
			if cmd, _ := hm["command"].(string); strings.Contains(cmd, "c3po ast hook") {
				return true
			}
		}
	}
	return false
}

func writeJSONIfChanged(path string, old []byte, obj map[string]any) error {
	next, err := json.MarshalIndent(obj, "", "  ")
	if err != nil {
		return err
	}
	next = append(next, '\n')
	if old != nil && bytes.Equal(old, next) {
		return nil
	}
	return writeFile(path, next)
}

func ensureGlobalAgentsBlock(home, c3poBin string) error {
	path := filepath.Join(home, globalAgentsMD)
	if _, err := os.Stat(filepath.Dir(path)); err != nil {
		return nil
	}
	out, err := exec.Command(c3poBin, "ast", "agents-block").Output()
	if err != nil {
		return nil
	}
	block := strings.TrimSpace(string(out))
	if !strings.Contains(block, astBlockBegin) || !strings.Contains(block, astBlockEnd) {
		return nil
	}
	old, err := readFile(path, false)
	if err != nil {
		return err
	}
	next := upsertManagedBlock(string(old), block)
	if old != nil && string(old) == next {
		return nil
	}
	return writeFile(path, []byte(next))
}

func upsertManagedBlock(existing, block string) string {
	start := strings.Index(existing, astBlockBegin)
	end := strings.Index(existing, astBlockEnd)
	if start >= 0 && end > start {
		after := end + len(astBlockEnd)
		updated := existing[:start] + block + existing[after:]
		if !strings.HasSuffix(updated, "\n") {
			updated += "\n"
		}
		return updated
	}
	trimmed := strings.TrimRight(existing, "\n")
	if trimmed == "" {
		return block + "\n"
	}
	return trimmed + "\n\n" + block + "\n"
}
