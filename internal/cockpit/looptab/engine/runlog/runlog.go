package runlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/parser"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/runner"
	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/sqlxdb"
)

const importedRunsKey = "imported_runs"

const runColumns = "run_id, job_id, line, schedule, timezone, cwd, kind, prompt, command, started_at, finished_at, duration_millis, status, exit_code, summary, error, output_path"

// dbMu keeps import and row writes ordered in this process. Import inserts are
// one transaction and no-op once meta key imported_runs exists, including when
// another process imported first.
var dbMu sync.Mutex

type Store struct {
	paths    paths.Paths
	location *time.Location
}

type Record struct {
	RunID          string    `json:"run_id"`
	JobID          string    `json:"job_id"`
	Line           int       `json:"line"`
	Schedule       string    `json:"schedule"`
	Timezone       string    `json:"timezone,omitempty"`
	CWD            string    `json:"cwd"`
	Kind           string    `json:"kind,omitempty"`
	Prompt         string    `json:"prompt,omitempty"`
	Command        []string  `json:"command,omitempty"`
	StartedAt      time.Time `json:"started_at"`
	FinishedAt     time.Time `json:"finished_at"`
	DurationMillis int64     `json:"duration_millis"`
	Status         string    `json:"status"`
	ExitCode       int       `json:"exit_code"`
	Summary        string    `json:"summary"`
	Error          string    `json:"error,omitempty"`
	OutputPath     string    `json:"output_path,omitempty"`
}

type runRow struct {
	RunID          string  `json:"run_id"`
	JobID          string  `json:"job_id"`
	Line           int     `json:"line"`
	Schedule       string  `json:"schedule"`
	Timezone       *string `json:"timezone"`
	CWD            *string `json:"cwd"`
	Kind           *string `json:"kind"`
	Prompt         *string `json:"prompt"`
	Command        *string `json:"command"`
	StartedAt      string  `json:"started_at"`
	FinishedAt     string  `json:"finished_at"`
	DurationMillis int64   `json:"duration_millis"`
	Status         string  `json:"status"`
	ExitCode       int     `json:"exit_code"`
	Summary        *string `json:"summary"`
	Error          *string `json:"error"`
	OutputPath     *string `json:"output_path"`
}

func NewStore(p paths.Paths) Store {
	return Store{paths: p, location: time.UTC}
}

func (s Store) WithLocation(location *time.Location) Store {
	if location != nil {
		s.location = location
	}
	return s
}

func RecordFromResult(job parser.Job, result runner.Result) (Record, error) {
	status := "ok"
	errorText := ""
	if result.Err != nil {
		status = "failed"
		errorText = result.Err.Error()
	}

	if result.FinishedAt.IsZero() {
		result.FinishedAt = time.Now()
	}

	record := Record{
		RunID:          runID(job.ID, result.StartedAt),
		JobID:          job.ID,
		Line:           job.Line,
		Schedule:       job.Schedule,
		Timezone:       job.Timezone,
		Kind:           string(job.Kind),
		CWD:            job.CWD,
		Prompt:         job.Prompt,
		Command:        job.Command,
		StartedAt:      result.StartedAt,
		FinishedAt:     result.FinishedAt,
		DurationMillis: result.FinishedAt.Sub(result.StartedAt).Milliseconds(),
		Status:         status,
		ExitCode:       result.ExitCode,
		Summary:        Summarize(result.Output, errorText),
		Error:          errorText,
	}
	return record, nil
}

func SkippedRecord(job parser.Job, reason string) Record {
	now := time.Now()
	return Record{
		RunID:          runID(job.ID, now),
		JobID:          job.ID,
		Line:           job.Line,
		Schedule:       job.Schedule,
		Timezone:       job.Timezone,
		Kind:           string(job.Kind),
		CWD:            job.CWD,
		Prompt:         job.Prompt,
		Command:        job.Command,
		StartedAt:      now,
		FinishedAt:     now,
		DurationMillis: 0,
		Status:         "skipped",
		ExitCode:       -1,
		Summary:        reason,
		Error:          reason,
	}
}

func FailedRecord(job parser.Job, reason string) Record {
	now := time.Now()
	return Record{
		RunID:          runID(job.ID, now),
		JobID:          job.ID,
		Line:           job.Line,
		Schedule:       job.Schedule,
		Timezone:       job.Timezone,
		Kind:           string(job.Kind),
		CWD:            job.CWD,
		Prompt:         job.Prompt,
		Command:        job.Command,
		StartedAt:      now,
		FinishedAt:     now,
		DurationMillis: 0,
		Status:         "failed",
		ExitCode:       -1,
		Summary:        reason,
		Error:          reason,
	}
}

func (s Store) Save(record Record, output string) error {
	if err := paths.EnsureState(s.paths); err != nil {
		return err
	}
	if strings.TrimSpace(output) != "" {
		if record.OutputPath != "" {
			info, err := os.Stat(record.OutputPath)
			if err != nil || info.Size() == 0 {
				if err := os.WriteFile(record.OutputPath, []byte(output), 0o600); err != nil {
					return err
				}
			}
		} else {
			outputPath, err := s.writeOutput(record.RunID, output)
			if err != nil {
				return err
			}
			record.OutputPath = outputPath
		}
	}
	return s.withDB(func(dbPath string) error {
		statement, err := runInsert(record, false)
		if err != nil {
			return err
		}
		return sqlxdb.Exec(dbPath, statement)
	})
}

func (s Store) Records() ([]Record, error) {
	var records []Record
	err := s.withDB(func(dbPath string) error {
		var rows []runRow
		if err := sqlxdb.QueryJSON(dbPath, "SELECT "+runColumns+" FROM run ORDER BY id", &rows); err != nil {
			return err
		}
		if len(rows) == 0 {
			return nil
		}
		records = make([]Record, 0, len(rows))
		for _, row := range rows {
			record, err := recordFromRow(row)
			if err != nil {
				return err
			}
			records = append(records, record)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return records, nil
}

func (s Store) withDB(fn func(dbPath string) error) error {
	dbMu.Lock()
	defer dbMu.Unlock()
	dbPath, err := sqlxdb.Open(s.paths)
	if err != nil {
		return err
	}
	if err := importRuns(s.paths, dbPath); err != nil {
		return err
	}
	return fn(dbPath)
}

// importRuns loads runs.jsonl once. The rows and the imported_runs key commit
// together; a bad line rolls the import back.
func importRuns(p paths.Paths, dbPath string) error {
	_, ok, err := sqlxdb.Meta(dbPath, importedRunsKey)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	file, err := os.Open(historyPath(p))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return sqlxdb.EnsureMeta(dbPath, importedRunsKey, "1")
		}
		return err
	}
	defer file.Close()

	return sqlxdb.ExecStream(dbPath, func(w io.Writer) error {
		if _, err := io.WriteString(w, "BEGIN IMMEDIATE;\n"); err != nil {
			return err
		}
		scanner := bufio.NewScanner(file)
		scanner.Buffer(make([]byte, 64*1024), 32*1024*1024)
		lineNumber := 0
		for scanner.Scan() {
			lineNumber++
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) == 0 {
				continue
			}
			var record Record
			if err := json.Unmarshal(line, &record); err != nil {
				return fmt.Errorf("history line %d: %w", lineNumber, err)
			}
			statement, err := runInsert(record, true)
			if err != nil {
				return fmt.Errorf("history line %d: %w", lineNumber, err)
			}
			if _, err := io.WriteString(w, statement); err != nil {
				return err
			}
		}
		if err := scanner.Err(); err != nil {
			return err
		}
		if _, err := io.WriteString(w, sqlxdb.EnsureMetaSQL(importedRunsKey, "1")); err != nil {
			return err
		}
		_, err := io.WriteString(w, "COMMIT;\n")
		return err
	})
}

func historyPath(p paths.Paths) string {
	if p.HistoryFile != "" {
		return p.HistoryFile
	}
	return filepath.Join(p.StateDir, "runs.jsonl")
}

func runInsert(record Record, guard bool) (string, error) {
	command, err := commandSQL(record.Command)
	if err != nil {
		return "", err
	}
	values := strings.Join([]string{
		sqlxdb.Quote(record.RunID),
		sqlxdb.Quote(record.JobID),
		strconv.Itoa(record.Line),
		sqlxdb.Quote(record.Schedule),
		sqlxdb.OptionalText(record.Timezone),
		sqlxdb.OptionalText(record.CWD),
		sqlxdb.OptionalText(record.Kind),
		sqlxdb.OptionalText(record.Prompt),
		command,
		sqlxdb.Time(record.StartedAt),
		sqlxdb.Time(record.FinishedAt),
		strconv.FormatInt(record.DurationMillis, 10),
		sqlxdb.Quote(record.Status),
		strconv.Itoa(record.ExitCode),
		sqlxdb.OptionalText(record.Summary),
		sqlxdb.OptionalText(record.Error),
		sqlxdb.OptionalText(record.OutputPath),
	}, ", ")
	if guard {
		return "INSERT INTO run (" + runColumns + ") SELECT " + values + " WHERE NOT EXISTS (SELECT 1 FROM meta WHERE key = " + sqlxdb.Quote(importedRunsKey) + ");\n", nil
	}
	return "INSERT INTO run (" + runColumns + ") VALUES (" + values + ");\n", nil
}

func commandSQL(command []string) (string, error) {
	if len(command) == 0 {
		return "NULL", nil
	}
	encoded, err := json.Marshal(command)
	if err != nil {
		return "", err
	}
	return sqlxdb.Quote(string(encoded)), nil
}

func recordFromRow(row runRow) (Record, error) {
	started, err := sqlxdb.ParseTime(row.StartedAt)
	if err != nil {
		return Record{}, fmt.Errorf("run %s started_at: %w", row.RunID, err)
	}
	finished, err := sqlxdb.ParseTime(row.FinishedAt)
	if err != nil {
		return Record{}, fmt.Errorf("run %s finished_at: %w", row.RunID, err)
	}
	var command []string
	if row.Command != nil && *row.Command != "" && *row.Command != "null" {
		if err := json.Unmarshal([]byte(*row.Command), &command); err != nil {
			return Record{}, fmt.Errorf("run %s command: %w", row.RunID, err)
		}
	}
	return Record{
		RunID:          row.RunID,
		JobID:          row.JobID,
		Line:           row.Line,
		Schedule:       row.Schedule,
		Timezone:       deref(row.Timezone),
		CWD:            deref(row.CWD),
		Kind:           deref(row.Kind),
		Prompt:         deref(row.Prompt),
		Command:        command,
		StartedAt:      started,
		FinishedAt:     finished,
		DurationMillis: row.DurationMillis,
		Status:         row.Status,
		ExitCode:       row.ExitCode,
		Summary:        deref(row.Summary),
		Error:          deref(row.Error),
		OutputPath:     deref(row.OutputPath),
	}, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func Summarize(output, errorText string) string {
	lines := meaningfulLines(output)
	if len(lines) > 0 {
		return compact(lines[len(lines)-1])
	}
	if errorText != "" {
		return compact(errorText)
	}
	return "completed with no output"
}

func (s Store) writeOutput(runID, output string) (string, error) {
	path := filepath.Join(s.paths.LogDir, runID+".log")
	if err := os.WriteFile(path, []byte(output), 0o600); err != nil {
		return "", err
	}
	return path, nil
}

func runID(jobID string, started time.Time) string {
	return started.UTC().Format("20060102T150405.000000000Z") + "-" + jobID
}

func meaningfulLines(output string) []string {
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	clean := ansi.ReplaceAllString(output, "")
	var lines []string
	for _, line := range strings.Split(clean, "\n") {
		line = compact(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	return lines
}

func compact(input string) string {
	return strings.Join(strings.FieldsFunc(input, unicode.IsSpace), " ")
}

func PrintTail(w io.Writer, path string, limit int) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	lines := strings.Split(strings.TrimRight(string(content), "\n"), "\n")
	if len(lines) > limit {
		lines = lines[len(lines)-limit:]
	}
	for _, line := range lines {
		fmt.Fprintf(w, "  %s\n", line)
	}
	return nil
}
