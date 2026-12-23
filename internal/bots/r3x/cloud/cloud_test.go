package cloud

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSyncPutsALocalTrackAndPullsAMissingOne(t *testing.T) {
	root := t.TempDir()
	t.Setenv("S3_ROOT", root)
	t.Setenv("S3_SSH", "")
	music := t.TempDir()
	track := filepath.Join(music, "focus", "Flow.mp3")
	if err := os.MkdirAll(filepath.Dir(track), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(track, []byte("mp3"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Sync(music); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(track); err != nil {
		t.Fatal(err)
	}
	if err := Sync(music); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(track)
	if err != nil || string(body) != "mp3" {
		t.Fatalf("%q %v", body, err)
	}
}
