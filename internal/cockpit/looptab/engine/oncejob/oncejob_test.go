package oncejob

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/parser"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
)

func TestStoreClaimsOncePerJobPerLoad(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	store := NewStore(paths.Paths{
		StateDir:  temp,
		ActiveDir: filepath.Join(temp, "active"),
		LogDir:    filepath.Join(temp, "logs"),
	})
	job := parser.Job{
		ID:       "abcd1234",
		Line:     1,
		Schedule: "now",
		CWD:      temp,
		Prompt:   "Run once.",
	}
	firstLoad := time.Date(2026, 6, 10, 1, 0, 0, 0, time.UTC)
	secondLoad := time.Date(2026, 6, 10, 1, 1, 0, 0, time.UTC)

	claimed, err := store.Claim(job, firstLoad)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("expected first claim to run")
	}

	claimed, err = store.Claim(job, firstLoad)
	if err != nil {
		t.Fatal(err)
	}
	if claimed {
		t.Fatal("expected duplicate claim to be skipped")
	}

	claimed, err = store.Claim(job, secondLoad)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("expected same job in a new load to be claimed")
	}
	if _, err := os.Stat(filepath.Join(temp, "state.sqlite")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(temp, "now-runs.json")); !os.IsNotExist(err) {
		t.Fatalf("now-runs.json should not be the live store: %v", err)
	}
	if _, err := os.Stat(filepath.Join(temp, "sqlx-root")); !os.IsNotExist(err) {
		t.Fatalf("non-default state wrote sqlx root: %v", err)
	}
}

func TestStoreMigratesLegacyJobClaimOnlyForCurrentLoad(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	store := NewStore(paths.Paths{
		StateDir:  temp,
		ActiveDir: filepath.Join(temp, "active"),
		LogDir:    filepath.Join(temp, "logs"),
	})
	job := parser.Job{
		ID:       "abcd1234",
		Line:     1,
		Schedule: "now",
		CWD:      temp,
		Prompt:   "Run once.",
	}
	legacyClaimedAt := time.Date(2026, 6, 10, 1, 0, 0, 0, time.UTC)
	state := State{
		Jobs: map[string]Claim{
			job.ID: {
				JobID:     job.ID,
				ClaimedAt: legacyClaimedAt,
			},
		},
	}
	body, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	body = append(body, '\n')
	path := filepath.Join(temp, "now-runs.json")
	if err := os.WriteFile(path, body, 0o600); err != nil {
		t.Fatal(err)
	}

	loadedAt := legacyClaimedAt.Add(-time.Minute)
	claimed, err := store.Claim(job, loadedAt)
	if err != nil {
		t.Fatal(err)
	}
	if claimed {
		t.Fatal("legacy claim should block the already-loaded file")
	}
	kept, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != string(body) {
		t.Fatal("import should leave now-runs.json on disk")
	}
	db := filepath.Join(temp, "state.sqlite")
	if got := sqliteScalar(t, db, "SELECT COUNT(*) FROM now_claim WHERE claim_key = '"+job.ID+"'"); got != "0" {
		t.Fatalf("legacy key still present: %s", got)
	}
	if got := sqliteScalar(t, db, "SELECT COUNT(*) FROM now_claim WHERE claim_key = '"+claimKey(job.ID, LoadID(loadedAt))+"'"); got != "1" {
		t.Fatalf("migrated claim count = %s", got)
	}

	claimed, err = store.Claim(job, legacyClaimedAt.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("legacy claim should not block a later saved file")
	}
}

func TestStoreImportsNowClaimsOnce(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	store := NewStore(paths.Paths{StateDir: temp})
	claimedAt := time.Date(2026, 6, 10, 1, 2, 3, 123456789, time.UTC)
	state := State{
		Jobs: map[string]Claim{
			"abcd1234": {
				JobID:     "abcd1234",
				Line:      4,
				Schedule:  "now",
				CWD:       temp,
				Prompt:    "once",
				ClaimedAt: claimedAt,
			},
		},
	}
	raw, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	raw = append(raw, '\n')
	path := filepath.Join(temp, "now-runs.json")
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	other := parser.Job{ID: "eeeeeeee", Line: 2, Schedule: "now", CWD: temp, Prompt: "other"}
	claimed, err := store.Claim(other, claimedAt)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("expected other job to claim")
	}
	db := filepath.Join(temp, "state.sqlite")
	if got := sqliteScalar(t, db, "SELECT claimed_at FROM now_claim WHERE claim_key = 'abcd1234'"); got != claimedAt.Format(time.RFC3339Nano) {
		t.Fatalf("imported claimed_at = %s", got)
	}
	if got := sqliteScalar(t, db, "SELECT line || ' ' || schedule FROM now_claim WHERE claim_key = 'abcd1234'"); got != "4 now" {
		t.Fatalf("imported claim = %s", got)
	}
	if got := sqliteScalar(t, db, "SELECT load_id IS NULL AND loaded_at IS NULL FROM now_claim WHERE claim_key = 'abcd1234'"); got != "1" {
		t.Fatalf("expected null load fields, got %s", got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}

	state.Jobs["ffffeeee"] = Claim{JobID: "ffffeeee", Line: 9, Schedule: "now", ClaimedAt: claimedAt}
	rewritten, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(rewritten, '\n'), 0o600); err != nil {
		t.Fatal(err)
	}
	fresh := parser.Job{ID: "ffffeeee", Line: 9, Schedule: "now", CWD: temp, Prompt: "new"}
	claimed, err = store.Claim(fresh, claimedAt)
	if err != nil {
		t.Fatal(err)
	}
	if !claimed {
		t.Fatal("rewritten now-runs.json should not import again")
	}
	if got := sqliteScalar(t, db, "SELECT COUNT(*) FROM now_claim WHERE claim_key = 'abcd1234'"); got != "1" {
		t.Fatalf("original claim count = %s", got)
	}
}

func sqliteScalar(t *testing.T, db, query string) string {
	t.Helper()
	bin := os.Getenv("SQLX_SQLITE")
	if bin == "" {
		bin = "/usr/bin/sqlite3"
	}
	out, err := exec.Command(bin, "-batch", db, query).CombinedOutput()
	if err != nil {
		t.Fatalf("sqlite: %v: %s", err, out)
	}
	return strings.TrimSpace(string(out))
}
