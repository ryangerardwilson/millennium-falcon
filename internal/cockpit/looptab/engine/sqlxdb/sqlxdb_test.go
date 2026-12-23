package sqlxdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ryangerardwilson/millennium-falcon/internal/cockpit/looptab/engine/paths"
)

func TestDatabaseFileUsesSQLXForDefaultState(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("SQLX_ROOT", "")
	t.Setenv("XDG_STATE_HOME", "")
	stateDir := filepath.Join(home, ".local", "state", "looptab")
	got, err := databaseFile(paths.Paths{StateDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(home, ".sqlx", "data", DatabaseName+".sqlite")
	if got != want {
		t.Fatalf("database = %s, want %s", got, want)
	}
	orm, ok := ormFile(got)
	if !ok || orm != filepath.Join(home, ".sqlx", "orm", DatabaseName) {
		t.Fatalf("orm = %s ok=%v", orm, ok)
	}

	root := t.TempDir()
	t.Setenv("SQLX_ROOT", root)
	got, err = databaseFile(paths.Paths{StateDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	want = filepath.Join(root, "data", DatabaseName+".sqlite")
	if got != want {
		t.Fatalf("SQLX_ROOT database = %s, want %s", got, want)
	}
	orm, ok = ormFile(got)
	if !ok || orm != filepath.Join(root, "orm", DatabaseName) {
		t.Fatalf("SQLX_ROOT orm = %s ok=%v", orm, ok)
	}
}

func TestDatabaseFileUsesStateSQLiteOutsideDefault(t *testing.T) {
	root := t.TempDir()
	t.Setenv("SQLX_ROOT", filepath.Join(root, "sqlx"))
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "xdg"))
	stateDir := filepath.Join(root, "custom")
	got, err := databaseFile(paths.Paths{StateDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(stateDir, "state.sqlite")
	if got != want {
		t.Fatalf("database = %s, want %s", got, want)
	}
	if _, ok := ormFile(got); ok {
		t.Fatal("state.sqlite should not have an orm path")
	}
}

func TestOpenDefaultStateWritesSQLXDatabase(t *testing.T) {
	root := t.TempDir()
	sqlx := filepath.Join(root, "sqlx")
	xdg := filepath.Join(root, "xdg")
	t.Setenv("SQLX_ROOT", sqlx)
	t.Setenv("XDG_STATE_HOME", xdg)
	stateDir := filepath.Join(xdg, "looptab")

	db, err := Open(paths.Paths{StateDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	if db != filepath.Join(sqlx, "data", DatabaseName+".sqlite") {
		t.Fatalf("database = %s", db)
	}
	if _, err := Open(paths.Paths{StateDir: stateDir}); err != nil {
		t.Fatal(err)
	}

	assertPerm(t, db, 0o600)
	assertPerm(t, filepath.Dir(db), 0o700)
	assertPerm(t, sqlx, 0o700)
	orm := filepath.Join(sqlx, "orm", DatabaseName)
	assertPerm(t, filepath.Dir(orm), 0o700)
	assertPerm(t, orm, 0o600)
	body, err := os.ReadFile(orm)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != ormText() {
		t.Fatalf("orm file = %q", string(body))
	}

	var count []struct {
		N int `json:"n"`
	}
	if err := QueryJSON(db, "SELECT COUNT(*) AS n FROM sqlx_orm", &count); err != nil {
		t.Fatal(err)
	}
	if len(count) != 1 || count[0].N != 3 {
		t.Fatalf("sqlx_orm rows = %+v", count)
	}
	var mode []struct {
		JournalMode string `json:"journal_mode"`
	}
	if err := QueryJSON(db, "PRAGMA journal_mode", &mode); err != nil {
		t.Fatal(err)
	}
	if len(mode) != 1 || mode[0].JournalMode != "wal" {
		t.Fatalf("journal_mode = %+v", mode)
	}
	assertColumn(t, db, "run", "run_id", "TEXT", 1, 0)
	assertColumn(t, db, "run", "command", "TEXT", 0, 0)
	assertColumn(t, db, "run", "started_at", "TEXT", 1, 0)
	assertColumn(t, db, "now_claim", "claim_key", "TEXT", 1, 0)
	assertColumn(t, db, "now_claim", "loaded_at", "TEXT", 0, 0)
	assertColumn(t, db, "meta", "key", "TEXT", 1, 0)
	if _, err := os.Stat(stateDir); !os.IsNotExist(err) {
		t.Fatalf("opening the database should not create the state dir: %v", err)
	}
}

func TestOpenCustomStateSkipsSQLX(t *testing.T) {
	root := t.TempDir()
	sqlx := filepath.Join(root, "sqlx")
	t.Setenv("SQLX_ROOT", sqlx)
	t.Setenv("XDG_STATE_HOME", filepath.Join(root, "xdg"))
	stateDir := filepath.Join(root, "custom")

	db, err := Open(paths.Paths{StateDir: stateDir})
	if err != nil {
		t.Fatal(err)
	}
	if db != filepath.Join(stateDir, "state.sqlite") {
		t.Fatalf("database = %s", db)
	}
	assertPerm(t, db, 0o600)
	assertPerm(t, stateDir, 0o700)
	if _, err := os.Stat(sqlx); !os.IsNotExist(err) {
		t.Fatalf("custom state wrote sqlx root: %v", err)
	}
	if _, err := os.Stat(filepath.Join(stateDir, "orm")); !os.IsNotExist(err) {
		t.Fatalf("custom state wrote an orm directory: %v", err)
	}
}

func assertPerm(t *testing.T, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != want {
		t.Fatalf("%s mode %o, want %o", path, info.Mode().Perm(), want)
	}
}

func assertColumn(t *testing.T, db, table, name, kind string, notNull, pk int) {
	t.Helper()
	var cols []struct {
		Name    string `json:"name"`
		Type    string `json:"type"`
		NotNull int    `json:"notnull"`
		PK      int    `json:"pk"`
	}
	if err := QueryJSON(db, "SELECT name, type, \"notnull\", pk FROM pragma_table_info('"+table+"')", &cols); err != nil {
		t.Fatal(err)
	}
	for _, col := range cols {
		if col.Name != name {
			continue
		}
		if col.Type != kind || col.NotNull != notNull || col.PK != pk {
			t.Fatalf("%s.%s = %+v", table, name, col)
		}
		return
	}
	t.Fatalf("%s.%s missing", table, name)
}
