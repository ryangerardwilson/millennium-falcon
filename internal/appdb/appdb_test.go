package appdb

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const model = "model note\n  id integer primary key\n  body text not null\n"

// stubS3 answers get with $S3_GET and exit 1 when it is set, and put with
// $S3_PUT and exit 1 when it is set.
const stubS3 = `#!/bin/bash
echo "$*" >>"$S3_LOG"
case "$1" in
get) [[ -z $S3_GET ]] || { echo "$S3_GET"; exit 1; } ;;
put) [[ -z $S3_PUT ]] || { echo "$S3_PUT"; exit 1; } ;;
esac
exit 0
`

func stubPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "s3"), []byte(stubS3), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	t.Setenv("S3_LOG", filepath.Join(dir, "s3.log"))
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SQLX_ROOT", "")
	t.Setenv("SQLX_RUNTIME", "")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	return filepath.Join(dir, "s3.log")
}

func TestPrepareCreatesAFreshFileWhenS3HasNone(t *testing.T) {
	stubPath(t)
	t.Setenv("S3_GET", "object not found")
	path := File("demo")

	if err := Prepare(path, "demo", model); err != nil {
		t.Fatal(err)
	}
	if err := Exec(path, "INSERT INTO note (body) VALUES ('kept')"); err != nil {
		t.Fatal(err)
	}
}

func TestPrepareStopsBeforeCreatingAFileOnAnotherGetError(t *testing.T) {
	stubPath(t)
	t.Setenv("S3_GET", "connection refused")
	path := File("demo")

	err := Prepare(path, "demo", model)

	if err == nil || !strings.Contains(err.Error(), "s3 get s3://backups/demo.sqlite: connection refused") {
		t.Fatalf("Prepare error = %v", err)
	}
	if _, statErr := os.Stat(path); !os.IsNotExist(statErr) {
		t.Fatalf("a failed get created %s: %v", path, statErr)
	}
}

func TestPublishObjectReturnsAFailedPut(t *testing.T) {
	stubPath(t)
	t.Setenv("S3_PUT", "access denied")
	path := filepath.Join(t.TempDir(), "demo.sqlite")

	err := PublishObject(path, "demo")

	if err == nil || err.Error() != "s3 put s3://backups/demo.sqlite: access denied" {
		t.Fatalf("PublishObject error = %v", err)
	}
}

func TestSQLXRootSkipsS3(t *testing.T) {
	log := stubPath(t)
	root := t.TempDir()
	t.Setenv("SQLX_ROOT", root)
	path := File("demo")

	if err := Prepare(path, "demo", model); err != nil {
		t.Fatal(err)
	}
	if err := PublishObject(path, "demo"); err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(root, "data", "demo.sqlite") {
		t.Fatalf("File = %s", path)
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Fatalf("SQLX_ROOT reached s3: %v", err)
	}
}

func TestPublishExistingSkipsMissingFilesAndStopsAtAFailedPut(t *testing.T) {
	log := stubPath(t)
	for _, name := range []string{"one", "two"} {
		path := File(name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	copied, err := PublishExisting("one", "missing", "two")
	if err != nil || strings.Join(copied, ",") != "one,two" {
		t.Fatalf("PublishExisting = %q, %v", copied, err)
	}
	if data, _ := os.ReadFile(log); strings.Contains(string(data), "missing") {
		t.Fatalf("a missing file was put: %s", data)
	}

	t.Setenv("S3_PUT", "access denied")
	copied, err = PublishExisting("one", "two")
	if err == nil || len(copied) != 0 {
		t.Fatalf("PublishExisting after a failed put = %q, %v", copied, err)
	}
}

func TestPublishObjectMirrorsLocallyEvenWhenS3PutFailsAndRestoresOffline(t *testing.T) {
	stubPath(t)
	t.Setenv("S3_GET", "object not found")
	path := File("demo")
	if err := Prepare(path, "demo", model); err != nil {
		t.Fatal(err)
	}
	if err := Exec(path, "INSERT INTO note (body) VALUES ('offline-kept')"); err != nil {
		t.Fatal(err)
	}

	t.Setenv("S3_PUT", "network unreachable")
	if err := PublishObject(path, "demo"); err == nil {
		t.Fatal("expected s3 put failure")
	}
	mirror := MirrorFile("demo")
	if _, err := os.Stat(mirror); err != nil {
		t.Fatalf("local mirror missing after failed put: %v", err)
	}
	if !hasPendingMarker(mirror) {
		t.Fatal("expected .pending marker after failed put")
	}

	// Simulate power loss wiping $XDG_RUNTIME_DIR and cold boot with no network.
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("S3_GET", "network unreachable")
	newPath := File("demo")
	if err := Prepare(newPath, "demo", model); err != nil {
		t.Fatalf("offline Prepare with local mirror failed: %v", err)
	}
	var rows []struct {
		Body string `json:"body"`
	}
	if err := QueryJSON(newPath, "SELECT body FROM note", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Body != "offline-kept" {
		t.Fatalf("restored rows = %+v, want offline-kept", rows)
	}
}

func TestPrepareWithFreshnessPicksNewerBetweenMirrorAndS3(t *testing.T) {
	dir := t.TempDir()
	remoteDB := filepath.Join(dir, "remote.sqlite")
	s3Script := `#!/bin/bash
case "$1" in
  get) cp "$REMOTE_DB" "$3" ;;
  put) cp "$2" "$REMOTE_DB" ;;
esac
exit 0
`
	if err := os.WriteFile(filepath.Join(dir, "s3"), []byte(s3Script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	t.Setenv("HOME", t.TempDir())
	t.Setenv("SQLX_ROOT", "")
	t.Setenv("SQLX_RUNTIME", "")
	t.Setenv("REMOTE_DB", remoteDB)

	// Seed remote with 'remote-v1' and local mirror with 'local-v2'.
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if err := ApplyModels(remoteDB, model); err != nil {
		t.Fatal(err)
	}
	if err := Exec(remoteDB, "INSERT INTO note (body) VALUES ('remote-v1')"); err != nil {
		t.Fatal(err)
	}
	localSeed := filepath.Join(t.TempDir(), "local.sqlite")
	if err := ApplyModels(localSeed, model); err != nil {
		t.Fatal(err)
	}
	if err := Exec(localSeed, "INSERT INTO note (body) VALUES ('local-v2')"); err != nil {
		t.Fatal(err)
	}
	if err := MirrorObject(localSeed, "demo"); err != nil {
		t.Fatal(err)
	}

	// Case 1: preferLocal returns true -> local mirror wins.
	path1 := File("demo")
	if err := PrepareWithFreshness(path1, "demo", model, func(localPath, remotePath string) bool { return true }); err != nil {
		t.Fatal(err)
	}
	var rows []struct {
		Body string `json:"body"`
	}
	if err := QueryJSON(path1, "SELECT body FROM note", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Body != "local-v2" {
		t.Fatalf("preferLocal=true got %+v, want local-v2", rows)
	}

	// Case 2: preferLocal returns false -> remote S3 wins and refreshes mirror.
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	path2 := File("demo")
	if err := PrepareWithFreshness(path2, "demo", model, func(localPath, remotePath string) bool { return false }); err != nil {
		t.Fatal(err)
	}
	rows = nil
	if err := QueryJSON(path2, "SELECT body FROM note", &rows); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 1 || rows[0].Body != "remote-v1" {
		t.Fatalf("preferLocal=false got %+v, want remote-v1", rows)
	}
	if hasPendingMarker(MirrorFile("demo")) {
		t.Fatal("expected .pending cleared when remote won")
	}
}

func TestMirrorObjectSkipsIdenticalFileWithoutReMarkingPending(t *testing.T) {
	stubPath(t)
	t.Setenv("S3_GET", "object not found")
	path := File("demo")
	if err := Prepare(path, "demo", model); err != nil {
		t.Fatal(err)
	}
	if err := Exec(path, "INSERT INTO note (body) VALUES ('synced')"); err != nil {
		t.Fatal(err)
	}
	if err := PublishObject(path, "demo"); err != nil {
		t.Fatal(err)
	}
	if hasPendingMarker(MirrorFile("demo")) {
		t.Fatal("expected .pending cleared after successful PublishObject")
	}
	if err := MirrorObject(path, "demo"); err != nil {
		t.Fatal(err)
	}
	if hasPendingMarker(MirrorFile("demo")) {
		t.Fatal("MirrorObject re-marked .pending for an identical already-synced mirror")
	}
}
