package measure

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/bots/r2d2/ast/internal/config"
)

func TestCountCached(t *testing.T) {
	root := t.TempDir()
	mustWrite(t, filepath.Join(root, "a.go"), "package a\n")
	cfg := config.Default()
	cfg.Cache.Dir = t.TempDir()

	r1, err := CountCached(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if r1.LOC < 1 {
		t.Fatal(r1)
	}
	r2, err := CountCached(root, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if r2.LOC != r1.LOC || !r2.CacheHit {
		t.Fatalf("second call loc=%d (want %d) cacheHit=%v", r2.LOC, r1.LOC, r2.CacheHit)
	}
}

func BenchmarkCountCached(b *testing.B) {
	root := b.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.go"), []byte("package a\n"), 0o644); err != nil {
		b.Fatal(err)
	}
	cfg := config.Default()
	cfg.Cache.Dir = b.TempDir()
	if _, err := CountCached(root, cfg); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := CountCached(root, cfg); err != nil {
			b.Fatal(err)
		}
	}
}
