package runlog

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
)

func TestStoreSaveAndRecords(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	p := paths.Paths{
		StateDir:    temp,
		LogDir:      filepath.Join(temp, "logs"),
		HistoryFile: filepath.Join(temp, "runs.jsonl"),
	}
	store := NewStore(p)

	record := Record{
		RunID:          "run-1",
		JobID:          "abcd1234",
		Schedule:       "daily 11am",
		Timezone:       "Asia/Kolkata",
		CWD:            temp,
		Kind:           "command",
		Prompt:         "say 'hi'",
		Command:        []string{"echo", "say 'hi'"},
		StartedAt:      time.Date(2026, 6, 10, 10, 0, 0, 123456789, time.UTC),
		FinishedAt:     time.Date(2026, 6, 10, 10, 1, 0, 123456789, time.UTC),
		DurationMillis: int64(time.Minute / time.Millisecond),
		Status:         "ok",
		ExitCode:       0,
		Summary:        "Updated README and ran tests.",
	}
	if err := store.Save(record, "full output"); err != nil {
		t.Fatal(err)
	}

	records, err := store.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("expected 1 record, got %d", len(records))
	}
	got := records[0]
	if got.JobID != "abcd1234" || got.Timezone != "Asia/Kolkata" || got.Kind != "command" {
		t.Fatalf("unexpected record: %+v", got)
	}
	if !got.StartedAt.Equal(record.StartedAt) || !got.FinishedAt.Equal(record.FinishedAt) {
		t.Fatalf("times = %s %s", got.StartedAt, got.FinishedAt)
	}
	if len(got.Command) != 2 || got.Command[0] != "echo" || got.Command[1] != "say 'hi'" {
		t.Fatalf("command = %#v", got.Command)
	}
	content, err := os.ReadFile(got.OutputPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(content) != "full output" {
		t.Fatalf("unexpected output file content: %q", string(content))
	}
	db := filepath.Join(temp, "state.sqlite")
	wantCommand, err := json.Marshal(record.Command)
	if err != nil {
		t.Fatal(err)
	}
	if gotCommand := sqliteScalar(t, db, "SELECT command FROM run"); gotCommand != string(wantCommand) {
		t.Fatalf("stored command = %s", gotCommand)
	}
	if _, err := os.Stat(p.HistoryFile); !os.IsNotExist(err) {
		t.Fatalf("runs.jsonl should not be the live store: %v", err)
	}
	if _, err := os.Stat(filepath.Join(temp, "sqlx-root")); !os.IsNotExist(err) {
		t.Fatalf("non-default state wrote sqlx root: %v", err)
	}
}

func TestStoreImportsHistoryOnce(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	history := filepath.Join(temp, "runs.jsonl")
	p := paths.Paths{
		StateDir:    temp,
		LogDir:      filepath.Join(temp, "logs"),
		HistoryFile: history,
	}
	first := Record{
		RunID:          "run-1",
		JobID:          "abcd1234",
		Line:           3,
		Schedule:       "daily 11am",
		Timezone:       "UTC",
		CWD:            temp,
		Kind:           "command",
		Prompt:         "it's a test",
		Command:        []string{"echo", "it's"},
		StartedAt:      time.Date(2026, 6, 10, 10, 0, 0, 123456789, time.UTC),
		FinishedAt:     time.Date(2026, 6, 10, 10, 0, 1, 0, time.UTC),
		DurationMillis: 1000,
		Status:         "ok",
		ExitCode:       0,
		Summary:        "ok",
		OutputPath:     filepath.Join(temp, "logs", "run-1.log"),
	}
	second := first
	second.RunID = "run-2"
	second.ExitCode = 2
	second.Status = "failed"
	second.Error = "boom"
	body, err := json.Marshal(first)
	if err != nil {
		t.Fatal(err)
	}
	extra, err := json.Marshal(second)
	if err != nil {
		t.Fatal(err)
	}
	original := append(append(body, '\n'), append(extra, '\n')...)
	if err := os.WriteFile(history, original, 0o600); err != nil {
		t.Fatal(err)
	}

	store := NewStore(p)
	records, err := store.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("expected 2 imported records, got %d", len(records))
	}
	if records[0].Prompt != first.Prompt || records[0].Command[1] != "it's" || !records[0].StartedAt.Equal(first.StartedAt) {
		t.Fatalf("imported record = %+v", records[0])
	}
	if records[1].RunID != "run-2" || records[1].ExitCode != 2 || records[1].Error != "boom" {
		t.Fatalf("second record = %+v", records[1])
	}
	kept, err := os.ReadFile(history)
	if err != nil {
		t.Fatal(err)
	}
	if string(kept) != string(original) {
		t.Fatal("import should leave runs.jsonl on disk")
	}

	if err := os.WriteFile(history, append(original, []byte("{}\n")...), 0o600); err != nil {
		t.Fatal(err)
	}
	records, err = store.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("import ran again, got %d records", len(records))
	}

	if err := store.Save(Record{
		RunID:          "run-3",
		JobID:          "abcd1234",
		Schedule:       "daily 11am",
		StartedAt:      first.StartedAt.Add(time.Minute),
		FinishedAt:     first.StartedAt.Add(time.Minute),
		DurationMillis: 1,
		Status:         "ok",
		Summary:        "new",
	}, ""); err != nil {
		t.Fatal(err)
	}
	records, err = store.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || records[2].RunID != "run-3" {
		t.Fatalf("records after save = %+v", records)
	}
	kept, err = os.ReadFile(history)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(kept), "\n") != 3 {
		t.Fatalf("save wrote the jsonl file: %s", kept)
	}
}

func TestStoreImportRollsBackBadHistory(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(temp, "sqlx-root"))
	history := filepath.Join(temp, "runs.jsonl")
	record := Record{
		RunID:          "run-1",
		JobID:          "abcd1234",
		Schedule:       "daily 11am",
		StartedAt:      time.Date(2026, 6, 10, 10, 0, 0, 0, time.UTC),
		FinishedAt:     time.Date(2026, 6, 10, 10, 0, 1, 0, time.UTC),
		DurationMillis: 1000,
		Status:         "ok",
	}
	line, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	body := append(append(line, '\n'), []byte("{\"run_id\":\n")...)
	if err := os.WriteFile(history, body, 0o600); err != nil {
		t.Fatal(err)
	}
	store := NewStore(paths.Paths{
		StateDir:    temp,
		LogDir:      filepath.Join(temp, "logs"),
		HistoryFile: history,
	})
	if _, err := store.Records(); err == nil || !strings.Contains(err.Error(), "history line 2") {
		t.Fatalf("expected history line error, got %v", err)
	}
	db := filepath.Join(temp, "state.sqlite")
	if got := sqliteScalar(t, db, "SELECT COUNT(*) FROM run"); got != "0" {
		t.Fatalf("rolled-back import left %s rows", got)
	}
	if got := sqliteScalar(t, db, "SELECT COUNT(*) FROM meta WHERE key = 'imported_runs'"); got != "0" {
		t.Fatalf("failed import set meta: %s", got)
	}
	if _, err := store.Records(); err == nil || !strings.Contains(err.Error(), "history line 2") {
		t.Fatalf("expected import to retry, got %v", err)
	}
}

func TestSummarizeUsesLastMeaningfulLine(t *testing.T) {
	got := Summarize("starting\n\nChanged files and ran tests.\n", "")
	if got != "Changed files and ran tests." {
		t.Fatalf("unexpected summary: %q", got)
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
