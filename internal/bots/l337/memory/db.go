package memory

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

type cursorRow struct {
	Agent      string `gorm:"column:agent;primaryKey"`
	SessionID  string `gorm:"column:session_id;primaryKey"`
	SourcePath string `gorm:"column:source_path;not null"`
	ByteOffset int64  `gorm:"column:byte_offset;not null;default:0"`
	LineCount  int    `gorm:"column:line_count;not null;default:0"`
	Cwd        string `gorm:"column:cwd;not null;default:''"`
	UpdatedAt  string `gorm:"column:updated_at;not null"`
}

func (cursorRow) TableName() string { return "cursors" }

type dreamRunRow struct {
	Scope          string `gorm:"column:scope;primaryKey"`
	LastDreamAt    string `gorm:"column:last_dream_at;not null"`
	InboxProcessed int    `gorm:"column:inbox_processed;not null;default:0"`
}

func (dreamRunRow) TableName() string { return "dream_runs" }

type metaRow struct {
	Key   string `gorm:"column:key;primaryKey"`
	Value string `gorm:"column:value;not null"`
}

func (metaRow) TableName() string { return "meta" }

// syncRecordRow tracks per-key content hashes and durable pending S3 puts/deletes
// so Sync reconciles overwritten/diverged files and failed S3 writes (SO-4, SO-6).
type syncRecordRow struct {
	Key         string `gorm:"column:key;primaryKey"`
	ContentHash string `gorm:"column:content_hash;not null;default:''"`
	PendingOp   string `gorm:"column:pending_op;not null;default:'';index:idx_sync_pending"`
	UpdatedAt   int64  `gorm:"column:updated_at;not null;default:0"`
}

func (syncRecordRow) TableName() string { return "sync_records" }

type ftsDocRow struct {
	Key   string `gorm:"column:key"`
	Scope string `gorm:"column:scope"`
	Kind  string `gorm:"column:kind"`
	Title string `gorm:"column:title"`
	Body  string `gorm:"column:body"`
}

func (ftsDocRow) TableName() string { return "docs_fts" }

func openDB(dbPath string) (*gorm.DB, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return nil, err
	}
	if err := orm.Migrate(db,
		orm.Migration{
			Version: "001_l337_tables",
			Apply: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&cursorRow{}, &dreamRunRow{}, &metaRow{}); err != nil {
					return err
				}
				return tx.Exec(`CREATE VIRTUAL TABLE IF NOT EXISTS docs_fts USING fts5(
					key UNINDEXED,
					scope UNINDEXED,
					kind UNINDEXED,
					title,
					body,
					tokenize = 'unicode61 remove_diacritics 2'
				)`).Error
			},
		},
		orm.Migration{
			Version: "002_l337_sync_records",
			Apply: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&syncRecordRow{})
			},
		},
	); err != nil {
		_ = orm.Close(db)
		return nil, err
	}
	return db, nil
}

func contentSHA256(content string) string {
	sum := sha256.Sum256([]byte(content))
	return hex.EncodeToString(sum[:])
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
	err := e.db.Clauses(orm.Eq("agent", agent), orm.Eq("session_id", sessionID)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return cursorRow{}, false, nil
	}
	if err != nil {
		return cursorRow{}, false, err
	}
	return row, true, nil
}

func (e *Engine) setCursor(row cursorRow) error {
	row.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
	return e.db.Clauses(orm.Upsert(
		[]string{"agent", "session_id"},
		[]string{"source_path", "byte_offset", "line_count", "cwd", "updated_at"},
	)).Create(&row).Error
}

func (e *Engine) cursorCounts() (map[string]int, error) {
	var rows []struct {
		Agent string `gorm:"column:agent"`
		Count int    `gorm:"column:cnt"`
	}
	err := e.db.Model(&cursorRow{}).
		Select("agent, COUNT(*) AS cnt").
		Group("agent").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(rows))
	for _, r := range rows {
		out[r.Agent] = r.Count
	}
	return out, nil
}

func (e *Engine) lastDreamTime(scope string) (time.Time, bool, error) {
	var row dreamRunRow
	err := e.db.Clauses(orm.Eq("scope", scope)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return time.Time{}, false, nil
	}
	if err != nil {
		return time.Time{}, false, err
	}
	t, err := time.Parse(time.RFC3339, row.LastDreamAt)
	if err != nil {
		return time.Time{}, false, nil
	}
	return t, true, nil
}

func (e *Engine) recordDream(scope string, processed int) error {
	now := time.Now().UTC().Format(time.RFC3339)
	return e.db.Transaction(func(tx *gorm.DB) error {
		var existing dreamRunRow
		err := tx.Clauses(orm.Eq("scope", scope)).First(&existing).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return tx.Create(&dreamRunRow{
				Scope:          scope,
				LastDreamAt:    now,
				InboxProcessed: processed,
			}).Error
		}
		if err != nil {
			return err
		}
		existing.LastDreamAt = now
		existing.InboxProcessed += processed
		return tx.Save(&existing).Error
	})
}

func (e *Engine) upsertSyncRecordTx(tx *gorm.DB, key, hash, pendingOp string) error {
	rec := syncRecordRow{
		Key:         key,
		ContentHash: hash,
		PendingOp:   pendingOp,
		UpdatedAt:   time.Now().UTC().Unix(),
	}
	return tx.Clauses(orm.Upsert(
		[]string{"key"},
		[]string{"content_hash", "pending_op", "updated_at"},
	)).Create(&rec).Error
}

func (e *Engine) markSynced(key, hash string) error {
	return e.upsertSyncRecordTx(e.db, key, hash, "")
}

func (e *Engine) deleteSyncRecord(key string) error {
	return e.db.Clauses(orm.Eq("key", key)).Delete(&syncRecordRow{}).Error
}

func (e *Engine) listSyncRecords() (map[string]syncRecordRow, error) {
	var rows []syncRecordRow
	if err := e.db.Limit(10000).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make(map[string]syncRecordRow, len(rows))
	for _, r := range rows {
		out[r.Key] = r
	}
	return out, nil
}

func indexDocTx(tx *gorm.DB, key, content string) error {
	scope, kind := classifyKey(key)
	title := extractTitle(key, content)
	if err := tx.Clauses(orm.Eq("key", key)).Delete(&ftsDocRow{}).Error; err != nil {
		return err
	}
	if kind == "index" || kind == "archive" || strings.TrimSpace(content) == "" {
		return nil
	}
	return tx.Create(&ftsDocRow{
		Key:   key,
		Scope: scope,
		Kind:  kind,
		Title: title,
		Body:  content,
	}).Error
}

func (e *Engine) indexDoc(key, content string) error {
	return e.db.Transaction(func(tx *gorm.DB) error {
		return indexDocTx(tx, key, content)
	})
}

func (e *Engine) removeDocIndex(key string) error {
	return e.db.Transaction(func(tx *gorm.DB) error {
		return tx.Clauses(orm.Eq("key", key)).Delete(&ftsDocRow{}).Error
	})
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
	exprs := []clause.Expression{
		clause.Expr{SQL: "docs_fts MATCH ?", Vars: []any{ftsQuery}},
	}
	if scopeFilter != "" && scopeFilter != "all" {
		exprs = append(exprs, orm.Eq("scope", scopeFilter))
	}
	var hits []SearchHit
	err := e.db.Table("docs_fts").
		Select("key, scope, kind, title, snippet(docs_fts, 4, '[', ']', '...', 20) AS snippet").
		Clauses(exprs...).
		Order(clause.Expr{SQL: "bm25(docs_fts)"}).
		Limit(limit).
		Find(&hits).Error
	if err != nil {
		return nil, fmt.Errorf("search %q: %w", query, err)
	}
	return hits, nil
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
