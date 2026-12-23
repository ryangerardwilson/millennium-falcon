package reboot

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/tmux"
)

func TestCheckpointMirrorsExistingRuntimeDatabasesOffline(t *testing.T) {
	home := t.TempDir()
	runDir := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_RUNTIME_DIR", runDir)
	t.Setenv("SQLX_ROOT", "")
	t.Setenv("SQLX_RUNTIME", "")
	t.Setenv("TESSERACT_S3_TIMEOUT", "")

	// Seed a runtime peer DB that has not been mirrored yet.
	peerPath := appdb.File("tesseract-peers")
	if err := os.MkdirAll(filepath.Dir(peerPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(peerPath, []byte("sqlite-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Use an isolated API pointing at a nonexistent tmux socket so no real tmux is touched.
	api := tmux.NewAPI(map[string]string{
		"HOME": home,
		"TMUX": filepath.Join(t.TempDir(), "missing.sock") + ",0,0",
	})
	var errOut bytes.Buffer
	if err := Checkpoint(api, &errOut); err != nil {
		t.Fatalf("Checkpoint error = %v", err)
	}

	mirror := appdb.MirrorFile("tesseract-peers")
	got, err := os.ReadFile(mirror)
	if err != nil {
		t.Fatalf("mirror missing after Checkpoint: %v", err)
	}
	if string(got) != "sqlite-bytes" {
		t.Fatalf("mirror bytes = %q, want sqlite-bytes", got)
	}
	if gotEnv := os.Getenv("TESSERACT_S3_TIMEOUT"); gotEnv != "" {
		t.Fatalf("TESSERACT_S3_TIMEOUT leaked: %q", gotEnv)
	}
}
