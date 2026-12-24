package peer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

func TestK2soUsesMFSubcommandWhenK2soBinUnset(t *testing.T) {
	dir := t.TempDir()
	mfPath := filepath.Join(dir, "mf")
	script := "#!/bin/sh\nprintf '%s\n' \"$*\"\n"
	if err := os.WriteFile(mfPath, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	api := &tmux.API{Env: map[string]string{"PATH": dir}}
	out, err := k2so(api, "harness", "peer", "open", "--super")
	if err != nil {
		t.Fatalf("k2so via mf failed: %v", err)
	}
	if got := strings.TrimSpace(out); got != "k2so harness peer open --super" {
		t.Fatalf("got %q, want %q", got, "k2so harness peer open --super")
	}
}
