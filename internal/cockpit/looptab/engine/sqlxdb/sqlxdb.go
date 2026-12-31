package sqlxdb

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
)

const DatabaseName = "looptab"

// sqliteTimeoutMS is long because the first open can import a large runs.jsonl
// while holding the write lock.
const sqliteTimeoutMS = "120000"

const metaModel = "model meta\n" +
	"  id integer primary key\n" +
	"  key text not null\n" +
	"  value text\n"

const runModel = "model run\n" +
	"  id integer primary key\n" +
	"  run_id text not null\n" +
	"  job_id text not null\n" +
	"  line integer not null\n" +
	"  schedule text not null\n" +
	"  timezone text\n" +
	"  cwd text\n" +
	"  kind text\n" +
	"  prompt text\n" +
	"  command text\n" +
	"  started_at text not null\n" +
	"  finished_at text not null\n" +
	"  duration_millis integer not null\n" +
	"  status text not null\n" +
	"  exit_code integer not null\n" +
	"  summary text\n" +
	"  error text\n" +
	"  output_path text\n"

const nowClaimModel = "model now_claim\n" +
	"  id integer primary key\n" +
	"  claim_key text not null\n" +
	"  job_id text not null\n" +
	"  load_id text\n" +
	"  loaded_at text\n" +
	"  line integer not null\n" +
	"  schedule text not null\n" +
	"  cwd text\n" +
	"  prompt text\n" +
	"  claimed_at text not null\n"

const createORM = `CREATE TABLE IF NOT EXISTS sqlx_orm (
  model TEXT PRIMARY KEY,
  body TEXT NOT NULL,
  position INTEGER NOT NULL
)`

const createMeta = `CREATE TABLE IF NOT EXISTS meta (
  "id" INTEGER PRIMARY KEY,
  "key" TEXT NOT NULL,
  "value" TEXT
)`

const createRun = `CREATE TABLE IF NOT EXISTS run (
  "id" INTEGER PRIMARY KEY,
  "run_id" TEXT NOT NULL UNIQUE,
  "job_id" TEXT NOT NULL,
  "line" INTEGER NOT NULL CHECK ("line" >= 0),
  "schedule" TEXT NOT NULL,
  "timezone" TEXT,
  "cwd" TEXT,
  "kind" TEXT,
  "prompt" TEXT,
  "command" TEXT,
  "started_at" TEXT NOT NULL,
  "finished_at" TEXT NOT NULL,
  "duration_millis" INTEGER NOT NULL CHECK ("duration_millis" >= 0),
  "status" TEXT NOT NULL CHECK ("status" <> ''),
  "exit_code" INTEGER NOT NULL,
  "summary" TEXT,
  "error" TEXT,
  "output_path" TEXT
);
CREATE INDEX IF NOT EXISTS idx_run_job_id ON run("job_id")`

const createNowClaim = `CREATE TABLE IF NOT EXISTS now_claim (
  "id" INTEGER PRIMARY KEY,
  "claim_key" TEXT NOT NULL UNIQUE,
  "job_id" TEXT NOT NULL,
  "load_id" TEXT,
  "loaded_at" TEXT,
  "line" INTEGER NOT NULL CHECK ("line" >= 0),
  "schedule" TEXT NOT NULL,
  "cwd" TEXT,
  "prompt" TEXT,
  "claimed_at" TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_now_claim_job_id ON now_claim("job_id")`

// Open creates the looptab database and schema when missing.
// The default state directory uses $SQLX_ROOT/data (or ~/.sqlx) and writes
// the orm file. Any other state directory, including tests, uses state.sqlite
// inside that directory and does not write an orm file.
func Open(p paths.Paths) (string, error) {
	dbPath, err := databaseFile(p)
	if err != nil {
		return "", err
	}
	created := false
	if _, err := os.Stat(dbPath); errors.Is(err, os.ErrNotExist) {
		created = true
	} else if err != nil {
		return "", err
	}
	if err := ensure(dbPath); err != nil {
		if created {
			removeDB(dbPath)
		}
		return "", err
	}
	return dbPath, nil
}

func databaseFile(p paths.Paths) (string, error) {
	def, err := defaultStateDir()
	if err != nil {
		return "", err
	}
	if filepath.Clean(p.StateDir) == filepath.Clean(def) {
		root, err := sqlxRoot()
		if err != nil {
			return "", err
		}
		return filepath.Join(root, "data", DatabaseName+".sqlite"), nil
	}
	if strings.TrimSpace(p.StateDir) == "" {
		return "", errors.New("looptab state dir is empty")
	}
	return filepath.Join(p.StateDir, "state.sqlite"), nil
}

func defaultStateDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	root := os.Getenv("XDG_STATE_HOME")
	if root == "" {
		root = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(root, "looptab"), nil
}

func sqlxRoot() (string, error) {
	if root := os.Getenv("SQLX_ROOT"); root != "" {
		return root, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".sqlx"), nil
}

func ormFile(dbPath string) (string, bool) {
	if filepath.Base(dbPath) != DatabaseName+".sqlite" {
		return "", false
	}
	dataDir := filepath.Dir(dbPath)
	if filepath.Base(dataDir) != "data" {
		return "", false
	}
	return filepath.Join(filepath.Dir(dataDir), "orm", DatabaseName), true
}

func ensure(dbPath string) error {
	if err := prepareDirs(dbPath); err != nil {
		return err
	}
	sql := "PRAGMA journal_mode=WAL;\n" + createORM + ";\n" + createMeta + ";\n" + createRun + ";\n" + createNowClaim + ";\n" + ormUpsertSQL()
	if err := Exec(dbPath, sql); err != nil {
		return err
	}
	return writeORMFile(dbPath)
}

func prepareDirs(dbPath string) error {
	dataDir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dataDir, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(dataDir, 0o700); err != nil {
		return err
	}
	orm, ok := ormFile(dbPath)
	if !ok {
		return nil
	}
	root := filepath.Dir(dataDir)
	if err := os.Chmod(root, 0o700); err != nil {
		return err
	}
	ormDir := filepath.Dir(orm)
	if err := os.MkdirAll(ormDir, 0o700); err != nil {
		return err
	}
	return os.Chmod(ormDir, 0o700)
}

func ormText() string {
	return metaModel + "\n" + runModel + "\n" + nowClaimModel
}

func ormUpsertSQL() string {
	models := []struct {
		name string
		body string
		pos  int
	}{
		{"meta", metaModel, 0},
		{"run", runModel, 1},
		{"now_claim", nowClaimModel, 2},
	}
	var b strings.Builder
	for _, model := range models {
		fmt.Fprintf(&b, "INSERT INTO sqlx_orm(model, body, position) VALUES (%s, %s, %d) ON CONFLICT(model) DO UPDATE SET body = excluded.body, position = excluded.position;\n", Quote(model.name), Quote(model.body), model.pos)
	}
	return b.String()
}

func writeORMFile(dbPath string) error {
	orm, ok := ormFile(dbPath)
	if !ok {
		return nil
	}
	ormDir := filepath.Dir(orm)
	tmp, err := os.CreateTemp(ormDir, ".orm-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	done := false
	defer func() {
		if !done {
			_ = os.Remove(tmpName)
		}
	}()
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.WriteString(ormText()); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, orm); err != nil {
		return err
	}
	done = true
	return nil
}

func removeDB(path string) {
	_ = os.Remove(path)
	_ = os.Remove(path + "-wal")
	_ = os.Remove(path + "-shm")
}

func Quote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

func OptionalText(value string) string {
	if value == "" {
		return "NULL"
	}
	return Quote(value)
}

func Time(value time.Time) string {
	return Quote(value.Format(time.RFC3339Nano))
}

func OptionalTime(value time.Time) string {
	if value.IsZero() {
		return "NULL"
	}
	return Time(value)
}

func ParseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}
	return time.Parse(time.RFC3339Nano, value)
}

func Meta(dbPath, key string) (string, bool, error) {
	var rows []struct {
		Value *string `json:"value"`
	}
	if err := QueryJSON(dbPath, "SELECT value FROM meta WHERE key = "+Quote(key)+" LIMIT 1", &rows); err != nil {
		return "", false, err
	}
	if len(rows) == 0 {
		return "", false, nil
	}
	if rows[0].Value == nil {
		return "", true, nil
	}
	return *rows[0].Value, true, nil
}

func EnsureMetaSQL(key, value string) string {
	return "INSERT INTO meta(key, value) SELECT " + Quote(key) + ", " + Quote(value) + " WHERE NOT EXISTS (SELECT 1 FROM meta WHERE key = " + Quote(key) + ");\n"
}

func EnsureMeta(dbPath, key, value string) error {
	return Exec(dbPath, EnsureMetaSQL(key, value))
}

func QueryJSON(dbPath, sql string, dest any) error {
	raw, err := run(dbPath, sql, "-json")
	if err != nil {
		return err
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(raw), dest); err != nil {
		return fmt.Errorf("sqlite json: %w", err)
	}
	return nil
}

func Exec(dbPath, sql string) error {
	return ExecStream(dbPath, func(w io.Writer) error {
		_, err := io.WriteString(w, sql)
		return err
	})
}

// ExecStream sends SQL on sqlite3's stdin so a large import stays one process.
func ExecStream(dbPath string, write func(io.Writer) error) error {
	cmd := exec.Command(sqliteBin(), append(sqliteArgs(), dbPath)...)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return err
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return err
	}
	writeErr := write(stdin)
	closeErr := stdin.Close()
	waitErr := cmd.Wait()
	if waitErr != nil {
		_ = chmodDB(dbPath)
		return sqliteErr(dbPath, stdout.String(), stderr.String(), waitErr)
	}
	if writeErr != nil {
		_ = chmodDB(dbPath)
		return writeErr
	}
	if closeErr != nil {
		_ = chmodDB(dbPath)
		return closeErr
	}
	return chmodDB(dbPath)
}

func run(dbPath, sql string, flags ...string) (string, error) {
	args := append(sqliteArgs(flags...), dbPath, sql)
	cmd := exec.Command(sqliteBin(), args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		_ = chmodDB(dbPath)
		return stdout.String(), sqliteErr(dbPath, stdout.String(), stderr.String(), err)
	}
	if err := chmodDB(dbPath); err != nil {
		return stdout.String(), err
	}
	return stdout.String(), nil
}

func sqliteArgs(flags ...string) []string {
	args := []string{"-batch", "-cmd", ".timeout " + sqliteTimeoutMS, "-cmd", ".bail on"}
	args = append(args, flags...)
	return args
}

func sqliteBin() string {
	if bin := os.Getenv("SQLX_SQLITE"); bin != "" {
		return bin
	}
	return "/usr/bin/sqlite3"
}

func sqliteErr(dbPath, stdout, stderr string, err error) error {
	msg := strings.TrimSpace(stderr)
	if msg == "" {
		msg = strings.TrimSpace(stdout)
	}
	if msg == "" {
		msg = err.Error()
	}
	return fmt.Errorf("%s: %s", dbPath, msg)
}

func chmodDB(dbPath string) error {
	if _, err := os.Stat(dbPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.Chmod(dbPath, 0o600); err != nil {
		return err
	}
	for _, suffix := range []string{"-wal", "-shm"} {
		err := os.Chmod(dbPath+suffix, 0o600)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
