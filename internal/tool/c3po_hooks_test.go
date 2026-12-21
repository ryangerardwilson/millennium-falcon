package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureC3poAstHooksRegistersAllFourToolsAndAgentsMD(t *testing.T) {
	home := t.TempDir()
	c3poBin := filepath.Join(home, ".local", "bin", "c3po")
	writeTestFile(t, c3poBin, "#!/bin/sh\necho '<!-- rgw-ast:begin -->'\necho '# c3po ast boundary'\necho '<!-- rgw-ast:end -->'\n")
	if err := os.Chmod(c3poBin, 0o755); err != nil {
		t.Fatal(err)
	}

	grokPath := filepath.Join(home, grokConfig)
	writeTestFile(t, grokPath, "[ui]\ntheme = \"dark\"\n")
	claudePath := filepath.Join(home, claudeSettings)
	writeTestFile(t, claudePath, "{\"theme\":\"dark\",\"hooks\":{\"SessionEnd\":[{\"hooks\":[{\"type\":\"command\",\"command\":\"c3po mess tidy --hook\"}]}]}}\n")
	codexPath := filepath.Join(home, codexHooksFile)
	writeTestFile(t, codexPath, "{\"hooks\":{}}\n")
	agyDir := filepath.Join(home, ".gemini", "config")
	if err := os.MkdirAll(agyDir, 0o755); err != nil {
		t.Fatal(err)
	}
	agentsMD := filepath.Join(home, globalAgentsMD)
	writeTestFile(t, agentsMD, "<!-- user note -->\n")

	if err := EnsureC3poAstHooks(home, toolNames); err != nil {
		t.Fatalf("EnsureC3poAstHooks: %v", err)
	}

	grokOut := readTestFile(t, grokPath)
	if !strings.Contains(grokOut, "[[hooks.PreToolUse]]") || !strings.Contains(grokOut, "c3po ast hook") {
		t.Fatalf("grok hook missing:\n%s", grokOut)
	}

	var claudeObj map[string]any
	if err := json.Unmarshal([]byte(readTestFile(t, claudePath)), &claudeObj); err != nil {
		t.Fatal(err)
	}
	chooks := claudeObj["hooks"].(map[string]any)
	if chooks["SessionEnd"] == nil || !hasAstHookEntry(chooks["PreToolUse"].([]any)) {
		t.Fatalf("claude hooks unexpected: %+v", chooks)
	}

	var codexObj map[string]any
	if err := json.Unmarshal([]byte(readTestFile(t, codexPath)), &codexObj); err != nil {
		t.Fatal(err)
	}
	xhooks := codexObj["hooks"].(map[string]any)
	if !hasAstHookEntry(xhooks["PreToolUse"].([]any)) {
		t.Fatalf("codex hooks unexpected: %+v", xhooks)
	}

	var agyObj map[string]any
	if err := json.Unmarshal([]byte(readTestFile(t, filepath.Join(home, agyHooksFile))), &agyObj); err != nil {
		t.Fatal(err)
	}
	if agyObj["c3po-ast"] == nil {
		t.Fatalf("agy hooks missing c3po-ast: %+v", agyObj)
	}

	agentsOut := readTestFile(t, agentsMD)
	if !strings.Contains(agentsOut, "<!-- user note -->") || !strings.Contains(agentsOut, "<!-- rgw-ast:begin -->") {
		t.Fatalf("global AGENTS.md unexpected:\n%s", agentsOut)
	}

	// Second run must be idempotent.
	if err := EnsureC3poAstHooks(home, toolNames); err != nil {
		t.Fatalf("second EnsureC3poAstHooks: %v", err)
	}
	if strings.Count(readTestFile(t, grokPath), "[[hooks.PreToolUse]]") != 1 {
		t.Fatalf("grok hook duplicated")
	}
	if strings.Count(readTestFile(t, agentsMD), "<!-- rgw-ast:begin -->") != 1 {
		t.Fatalf("AGENTS.md block duplicated")
	}
}

func TestEnsureC3poAstHooksSkipsWhenBinaryMissing(t *testing.T) {
	home := t.TempDir()
	grokPath := filepath.Join(home, grokConfig)
	orig := "[ui]\ntheme = \"dark\"\n"
	writeTestFile(t, grokPath, orig)
	if err := EnsureC3poAstHooks(home, toolNames); err != nil {
		t.Fatalf("EnsureC3poAstHooks: %v", err)
	}
	if got := readTestFile(t, grokPath); got != orig {
		t.Fatalf("grok config modified without c3po: %s", got)
	}
}
