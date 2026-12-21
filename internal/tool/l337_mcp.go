package tool

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	claudeUserConfig = ".claude.json"
	agyMCPConfig     = ".gemini/config/mcp_config.json"
)

// EnsureL337MCP registers the l337 stdio MCP server across the named agent
// tools when ~/.local/bin/l337 exists. Missing l337 or missing tool config
// files are left untouched.
func EnsureL337MCP(home string, names []string) error {
	bin := filepath.Join(home, ".local", "bin", "l337")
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
	for _, name := range names {
		var applyErr error
		switch name {
		case "grok":
			applyErr = ensureTOMLMCP(filepath.Join(home, grokConfig), bin, true)
		case "codex":
			applyErr = ensureTOMLMCP(filepath.Join(home, codexConfig), bin, false)
		case "claude":
			applyErr = ensureJSONMCP(filepath.Join(home, claudeUserConfig), bin, false)
		case "agy":
			applyErr = ensureJSONMCP(filepath.Join(home, agyMCPConfig), bin, true)
		}
		if applyErr != nil {
			return fmt.Errorf("%s l337 mcp: %w", name, applyErr)
		}
	}
	return nil
}

func ensureTOMLMCP(path, bin string, withEnabled bool) error {
	old, err := readFile(path, false)
	if err != nil || old == nil {
		return err
	}
	doc, err := parseTOML(string(old))
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	table := tablePath("mcp_servers", "l337")
	if err := doc.set(table, "command", tomlString(bin)); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if err := doc.set(table, "args", tomlStrings([]string{"mcp"})); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if withEnabled {
		if err := doc.set(table, "enabled", tomlBool(true)); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	next := []byte(doc.String())
	if bytes.Equal(old, next) {
		return nil
	}
	return writeFile(path, next)
}

func ensureJSONMCP(path, bin string, allowEmpty bool) error {
	old, err := readFile(path, false)
	if err != nil || old == nil {
		return err
	}
	root := map[string]any{}
	trimmed := strings.TrimSpace(string(old))
	if trimmed == "" {
		if !allowEmpty {
			return nil
		}
	} else if err := json.Unmarshal(old, &root); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	servers, ok := root["mcpServers"].(map[string]any)
	if !ok || servers == nil {
		servers = map[string]any{}
	}
	if existing, ok := servers["l337"].(map[string]any); ok && l337EntryMatches(existing, bin) {
		return nil
	}
	servers["l337"] = map[string]any{
		"command": bin,
		"args":    []string{"mcp"},
	}
	root["mcpServers"] = servers
	next, err := json.MarshalIndent(root, "", "  ")
	if err != nil {
		return err
	}
	next = append(next, '\n')
	if bytes.Equal(old, next) {
		return nil
	}
	return writeFile(path, next)
}

func l337EntryMatches(entry map[string]any, bin string) bool {
	if cmd, _ := entry["command"].(string); cmd != bin {
		return false
	}
	rawArgs, ok := entry["args"].([]any)
	return ok && len(rawArgs) == 1 && rawArgs[0] == "mcp"
}
