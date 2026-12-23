package memory

import (
	"database/sql"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS cursors (
	agent TEXT NOT NULL,
	session_id TEXT NOT NULL,
	source_path TEXT NOT NULL,
	byte_offset INTEGER NOT NULL DEFAULT 0,
	line_count INTEGER NOT NULL DEFAULT 0,
	cwd TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL,
	PRIMARY KEY (agent, session_id)
);

CREATE TABLE IF NOT EXISTS dream_runs (
	scope TEXT PRIMARY KEY,
	last_dream_at TEXT NOT NULL,
	inbox_processed INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS meta (
	key TEXT PRIMARY KEY,
	value TEXT NOT NULL
);

CREATE VIRTUAL TABLE IF NOT EXISTS docs_fts USING fts5(
	key UNINDEXED,
	scope UNINDEXED,
	kind UNINDEXED,
	title,
	body,
	tokenize = 'unicode61 remove_diacritics 2'
);
`

type cursorRow struct {
	Agent      string
	SessionID  string
	SourcePath string
	ByteOffset int64
	LineCount  int
	Cwd        string
	UpdatedAt  string
}

func openDB(dbPath string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return nil, err
	}
	dsn := dbPath + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schemaSQL); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func (e *Engine) markKeep() {
	if e.cfg.LocalOnly || os.Getenv("S3_ROOT") != "" || os.Getenv("SQLX_ROOT") != "" {
		return
	}
	if _, err := exec.LookPath("nebula"); err != nil {
		return
	}
	_ = exec.Command("nebula", "keep", "mark", "l337", e.cfg.DBPath).Run()
}

func (e *Engine) getCursor(agent, sessionID string) (cursorRow, bool, error) {
	var row cursorRow
	err := e.db.QueryRow(
		`SELECT agent, session_id, source_path, byte_offset, line_count, cwd, updated_at
		 FROM cursors WHERE agent = ? AND session_id = ?`,
		agent, sessionID,
	).Scan(&row.Agent, &row.SessionID, &row.SourcePath, &row.ByteOffset, &row.LineCount, &row.Cwd, &row.UpdatedAt)
	if err == sql.ErrNoRows {
		return cursorRow{}, false, nil
	}
	if err != nil {
		return cursorRow{}, false, err
	}
	return row, true, nil
}

func (e *Engine) setCursor(row cursorRow) error {
	row.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	_, err := e.db.Exec(
		`INSERT INTO cursors(agent, session_id, source_path, byte_offset, line_count, cwd, updated_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(agent, session_id) DO UPDATE SET
		   source_path = excluded.source_path,
		   byte_offset = excluded.byte_offset,
		   line_count = excluded.line_count,
		   cwd = excluded.cwd,
		   updated_at = excluded.updated_at`,
		row.Agent, row.SessionID, row.SourcePath, row.ByteOffset, row.LineCount, row.Cwd, row.UpdatedAt,
	)
	return err
}

func (e *Engine) lastDreamTime(scope string) (time.Time, bool, error) {
	var raw string
	err := e.db.QueryRow(`SELECT last_dream_at FROM dream_runs WHERE scope = ?`, scope).Scan(&raw)
	if err == sql.ErrNoRows {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}, false, nil
	}
	return t, true, nil
}

func (e *Engine) recordDream(scope string, processed int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	_, err := e.db.Exec(
		`INSERT INTO dream_runs(scope, last_dream_at, inbox_processed)
		 VALUES(?, ?, ?)
		 ON CONFLICT(scope) DO UPDATE SET
		   last_dream_at = excluded.last_dream_at,
		   inbox_processed = dream_runs.inbox_processed + excluded.inbox_processed`,
		scope, now, processed,
	)
	return err
}

func (e *Engine) indexDoc(key, content string) error {
	scope, kind := classifyKey(key)
	title := extractTitle(key, content)
	if _, err := e.db.Exec(`DELETE FROM docs_fts WHERE key = ?`, key); err != nil {
		return err
	}
	if kind == "index" || kind == "archive" || strings.TrimSpace(content) == "" {
		return nil
	}
	_, err := e.db.Exec(
		`INSERT INTO docs_fts(key, scope, kind, title, body) VALUES(?, ?, ?, ?, ?)`,
		key, scope, kind, title, content,
	)
	return err
}

func (e *Engine) removeDocIndex(key string) error {
	_, err := e.db.Exec(`DELETE FROM docs_fts WHERE key = ?`, key)
	return err
}

// SearchHit is one FTS5 match returned by Engine.Search.
type SearchHit struct {
	Key     string `json:"key"`
	Scope   string `json:"scope"`
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
}

// Search queries the FTS5 index across topics and inbox observations.
// scopeFilter can be "", "all", "global", or a workspace scope string.
func (e *Engine) Search(query, scopeFilter string, limit int) ([]SearchHit, error) {
	if limit <= 0 {
		limit = 10
	}
	ftsQuery := sanitizeFTSQuery(query)
	if ftsQuery == "" {
		return nil, nil
	}
	sqlStmt := `SELECT key, scope, kind, title, snippet(docs_fts, 4, '[', ']', '...', 20)
		FROM docs_fts WHERE docs_fts MATCH ?`
	args := []any{ftsQuery}
	if scopeFilter != "" && scopeFilter != "all" {
		sqlStmt += ` AND scope = ?`
		args = append(args, scopeFilter)
	}
	sqlStmt += ` ORDER BY bm25(docs_fts) LIMIT ?`
	args = append(args, limit)
	rows, err := e.db.Query(sqlStmt, args...)
	if err != nil {
		return nil, fmt.Errorf("search %q: %w", query, err)
	}
	defer rows.Close()
	var hits []SearchHit
	for rows.Next() {
		var h SearchHit
		if err := rows.Scan(&h.Key, &h.Scope, &h.Kind, &h.Title, &h.Snippet); err != nil {
			return nil, err
		}
		hits = append(hits, h)
	}
	return hits, rows.Err()
}

func sanitizeFTSQuery(q string) string {
	fields := strings.Fields(q)
	if len(fields) == 0 {
		return ""
	}
	var quoted []string
	for _, f := range fields {
		clean := strings.ReplaceAll(f, `"`, "")
		if clean != "" {
			quoted = append(quoted, `"`+clean+`"`)
		}
	}
	return strings.Join(quoted, " ")
}

func classifyKey(key string) (scope, kind string) {
	key = strings.TrimPrefix(filepath.ToSlash(key), "/")
	parts := strings.Split(key, "/")
	if len(parts) < 2 {
		return "", "other"
	}
	var rest []string
	if parts[0] == GlobalScope {
		scope = GlobalScope
		rest = parts[1:]
	} else if parts[0] == "workspaces" && len(parts) >= 3 {
		scope = parts[0] + "/" + parts[1]
		rest = parts[2:]
	} else {
		return "", "other"
	}
	if len(rest) == 1 && rest[0] == "MEMORY.md" {
		return scope, "index"
	}
	if len(rest) >= 2 && rest[0] == "topics" {
		return scope, "topic"
	}
	if len(rest) >= 3 && rest[0] == "observations" && rest[1] == "_inbox" {
		return scope, "inbox"
	}
	if len(rest) >= 2 && rest[0] == "archive" {
		return scope, "archive"
	}
	return scope, "other"
}

func extractTitle(key, content string) string {
	for _, line := range strings.Split(content, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
		}
	}
	base := filepath.Base(key)
	return strings.TrimSuffix(base, ".md")
}
