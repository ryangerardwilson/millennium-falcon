package harness

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTesseractBinaryFindsMFOnPath(t *testing.T) {
	dir := t.TempDir()
	mfPath := filepath.Join(dir, "mf")
	script := "#!/bin/sh\nif [ \"$1\" = version ]; then echo 9.3.3; exit 0; fi\nexit 1\n"
	if err := os.WriteFile(mfPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := tesseractBinary(dir)
	if err != nil {
		t.Fatalf("tesseractBinary(%s): %v", dir, err)
	}
	if got != mfPath {
		t.Fatalf("got %q, want %q", got, mfPath)
	}
}

func TestMFShimsAndSelfPrefixRouteThroughK2so(t *testing.T) {
	if got := k2soSelfPrefix("/home/ryan/.mf/bin/mf"); len(got) != 1 || got[0] != "k2so" {
		t.Fatalf("k2soSelfPrefix(mf) = %v", got)
	}
	if got := k2soSelfPrefix("/tmp/harness.test"); len(got) != 0 {
		t.Fatalf("k2soSelfPrefix(test) = %v", got)
	}
	dir := t.TempDir()
	if err := writeShim(dir, "gh", "/home/ryan/.mf/bin/mf", "harness gh"); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(dir, "gh"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), "exec '/home/ryan/.mf/bin/mf' k2so harness gh") {
		t.Fatalf("unexpected shim body:\n%s", body)
	}
	disp := dispatcherScript("claude", "/home/ryan/.mf/bin/mf")
	if !strings.Contains(disp, "exec '/home/ryan/.mf/bin/mf' k2so claude") {
		t.Fatalf("unexpected dispatcher:\n%s", disp)
	}
}
