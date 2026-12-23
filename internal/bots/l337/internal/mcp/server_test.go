package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/l337/memory"
)

func TestMCPServeSearchAndRemember(t *testing.T) {
	home := t.TempDir()
	t.Setenv("S3_ROOT", t.TempDir())
	eng, err := memory.Open(memory.Config{
		HomeDir: home,
		DataDir: filepath.Join(home, "data"),
		DBPath:  filepath.Join(home, "data", "l337.sqlite"),
		Bucket:  "l337",
	})
	if err != nil {
		t.Fatal(err)
	}
	defer eng.Close()

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/list","params":{}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"memory_remember","arguments":{"scope":"global","text":"Use nebula keep for sqlite backup"}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"memory_search","arguments":{"query":"nebula keep"}}}`,
	}, "\n") + "\n"

	var out bytes.Buffer
	if err := Serve(context.Background(), eng, strings.NewReader(input), &out); err != nil {
		t.Fatalf("Serve: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("got %d responses, want 4:\n%s", len(lines), out.String())
	}
	var searchResp map[string]any
	if err := json.Unmarshal([]byte(lines[3]), &searchResp); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lines[3], "[nebula]") || !strings.Contains(lines[3], "[keep]") {
		t.Fatalf("search response missing match: %s", lines[3])
	}
}
