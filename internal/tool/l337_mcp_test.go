package tool

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEnsureL337MCPRegistersAllFourTools(t *testing.T) {
	home := t.TempDir()
	l337Bin := filepath.Join(home, ".local", "bin", "l337")
	writeTestFile(t, l337Bin, "#!/bin/sh\n")

	grokPath := filepath.Join(home, grokConfig)
	writeTestFile(t, grokPath, "[ui]\ntheme = \"dark\"\n\n[mcp_servers.other]\ncommand = \"other\"\n")
	codexPath := filepath.Join(home, codexConfig)
	writeTestFile(t, codexPath, "theme = \"mono\"\n\n[mcp_servers.docs]\nurl = \"https://example.com\"\n")
	claudePath := filepath.Join(home, claudeUserConfig)
	writeTestFile(t, claudePath, "{\"userID\":\"u1\",\"mcpServers\":{\"keep\":{\"command\":\"k\"}}}\n")
	agyPath := filepath.Join(home, agyMCPConfig)
	writeTestFile(t, agyPath, "")

	if err := EnsureL337MCP(home, toolNames); err != nil {
		t.Fatalf("EnsureL337MCP: %v", err)
	}

	grokOut := readTestFile(t, grokPath)
	if !strings.Contains(grokOut, "[mcp_servers.l337]") || !strings.Contains(grokOut, "enabled = true") || !strings.Contains(grokOut, "[mcp_servers.other]") {
		t.Fatalf("grok config unexpected:\n%s", grokOut)
	}
	codexOut := readTestFile(t, codexPath)
	if !strings.Contains(codexOut, "[mcp_servers.l337]") || !strings.Contains(codexOut, l337Bin) || !strings.Contains(codexOut, "[mcp_servers.docs]") {
		t.Fatalf("codex config unexpected:\n%s", codexOut)
	}

	var claudeObj map[string]any
	if err := json.Unmarshal([]byte(readTestFile(t, claudePath)), &claudeObj); err != nil {
		t.Fatal(err)
	}
	if claudeObj["userID"] != "u1" {
		t.Fatalf("claude userID lost: %+v", claudeObj)
	}
	cmcp := claudeObj["mcpServers"].(map[string]any)
	if cmcp["keep"] == nil || cmcp["l337"] == nil {
		t.Fatalf("claude mcpServers unexpected: %+v", cmcp)
	}

	var agyObj map[string]any
	if err := json.Unmarshal([]byte(readTestFile(t, agyPath)), &agyObj); err != nil {
		t.Fatal(err)
	}
	amcp := agyObj["mcpServers"].(map[string]any)
	if amcp["l337"] == nil {
		t.Fatalf("agy mcpServers missing l337: %+v", amcp)
	}
}

func TestEnsureL337MCPSkipsWhenBinaryMissing(t *testing.T) {
	home := t.TempDir()
	grokPath := filepath.Join(home, grokConfig)
	orig := "[ui]\ntheme = \"dark\"\n"
	writeTestFile(t, grokPath, orig)

	if err := EnsureL337MCP(home, toolNames); err != nil {
		t.Fatalf("EnsureL337MCP: %v", err)
	}
	if got := readTestFile(t, grokPath); got != orig {
		t.Fatalf("expected grok config untouched, got:\n%s", got)
	}
}

func writeTestFile(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
