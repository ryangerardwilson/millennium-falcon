package hook

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/ast/internal/config"
)

// BenchmarkHook measures the PreToolUse hook decision latency against the
// declared < 15 ms p95 budget (PF-1, PF-6).
func BenchmarkHook(b *testing.B) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\nfunc f() {}\n"), 0o644); err != nil {
		b.Fatal(err)
	}
	cfg := config.Default()
	cfg.ThresholdLOC = 1
	cfg.Enforcement.Mode = "auto"
	cfg.Cache.Dir = b.TempDir()

	payload := []byte(`{"tool_name":"Bash","tool_input":{"command":"rgw-ast status --json"}}`)
	var out bytes.Buffer
	// Warm the measure cache once before timing steady-state hook decisions.
	if err := Run(bytes.NewReader(payload), &out, cfg, root, root); err != nil {
		b.Fatal(err)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		out.Reset()
		if err := Run(bytes.NewReader(payload), &out, cfg, root, root); err != nil {
			b.Fatal(err)
		}
	}
}
