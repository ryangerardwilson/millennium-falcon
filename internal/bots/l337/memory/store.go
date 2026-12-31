package memory

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
	"github.com/ryangerardwilson/nebula/s3"
)

// RemoteStore abstracts cloud object sync behind a narrow port (BD-1, BD-2).
type RemoteStore interface {
	List(ctx context.Context, bucket, prefix string) ([]string, error)
	MakeBucket(ctx context.Context, bucket string) error
	Get(ctx context.Context, bucket, key, localPath string) error
	PutMakingBucket(ctx context.Context, localPath, bucket, key string) error
	Delete(ctx context.Context, bucket, key string) error
}

type nebulaS3Store struct{}

func (nebulaS3Store) List(ctx context.Context, bucket, prefix string) ([]string, error) {
	objs, err := s3.List(ctx, bucket, prefix)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(objs))
	for _, o := range objs {
		keys = append(keys, o.Key)
	}
	return keys, nil
}

func (nebulaS3Store) MakeBucket(ctx context.Context, bucket string) error {
	return s3.MakeBucket(ctx, bucket)
}

func (nebulaS3Store) Get(ctx context.Context, bucket, key, localPath string) error {
	return s3.Get(ctx, bucket, key, localPath)
}

func (nebulaS3Store) PutMakingBucket(ctx context.Context, localPath, bucket, key string) error {
	return s3.PutMakingBucket(ctx, localPath, bucket, key)
}

func (nebulaS3Store) Delete(ctx context.Context, bucket, key string) error {
	return s3.Delete(ctx, bucket, key)
}

// Engine owns l337's local mirror, remote sync port, ORM index, and worker.
type Engine struct {
	cfg    Config
	db     *gorm.DB
	remote RemoteStore
	worker Worker
}

// Entry represents a stored Markdown file inside a scope.
type Entry struct {
	Key   string `json:"key"`
	Scope string `json:"scope"`
	Kind  string `json:"kind"`
	Title string `json:"title"`
	Size  int64  `json:"size"`
}

// StatusReport summarizes l337 state across scopes and agent cursors.
type StatusReport struct {
	DataDir      string         `json:"data_dir"`
	Bucket       string         `json:"bucket"`
	LocalOnly    bool           `json:"local_only"`
	Scopes       []ScopeSummary `json:"scopes"`
	AgentCursors map[string]int `json:"agent_cursors"`
}

// ScopeSummary describes one global or workspace memory scope.
type ScopeSummary struct {
	Scope     string `json:"scope"`
	Topics    int    `json:"topics"`
	Inbox     int    `json:"inbox"`
	Archive   int    `json:"archive"`
	LastDream string `json:"last_dream,omitempty"`
}

// Open opens an Engine with the given config.
func Open(cfg Config) (*Engine, error) {
	if err := os.MkdirAll(cfg.StoreDir(), 0o755); err != nil {
		return nil, err
	}
	db, err := openDB(cfg.DBPath)
	if err != nil {
		return nil, err
	}
	e := &Engine{
		cfg:    cfg,
		db:     db,
		remote: nebulaS3Store{},
		worker: &CLIWorker{cfg: cfg},
	}
	return e, nil
}

// Close releases the underlying SQLite handle.
func (e *Engine) Close() error {
	if e.db == nil {
		return nil
	}
	return orm.Close(e.db)
}

// Config returns a copy of the engine's config.
func (e *Engine) Config() Config { return e.cfg }

// SetWorker replaces the LLM worker (used by tests or custom integrations).
func (e *Engine) SetWorker(w Worker) { e.worker = w }

// SetRemote replaces the remote object store (used by local substitutes/tests).
func (e *Engine) SetRemote(r RemoteStore) {
	if r != nil {
		e.remote = r
	}
}

func (e *Engine) localPath(key string) (string, error) {
	clean := strings.TrimPrefix(filepath.ToSlash(filepath.Clean("/"+key)), "/")
	if clean == "" || clean == "." || strings.Contains(clean, "..") {
		return "", fmt.Errorf("invalid memory key %q", key)
	}
	full := filepath.Join(e.cfg.StoreDir(), filepath.FromSlash(clean))
	rel, err := filepath.Rel(e.cfg.StoreDir(), full)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("key escapes store: %q", key)
	}
	return full, nil
}

// ReadFile reads one Markdown file from the local mirror by key.
func (e *Engine) ReadFile(key string) (string, error) {
	p, err := e.localPath(key)
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// WriteFile writes a Markdown file locally, updates FTS5 and durable sync
// outbox in one SQLite transaction, and pushes to the remote store (SO-4, SO-6).
func (e *Engine) WriteFile(ctx context.Context, key, content string) error {
	p, err := e.localPath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return err
	}
	hash := contentSHA256(content)
	pending := ""
	if !e.cfg.LocalOnly {
		pending = "put"
	}
	if err := e.db.Transaction(func(tx *gorm.DB) error {
		if err := indexDocTx(tx, key, content); err != nil {
			return err
		}
		return e.upsertSyncRecordTx(tx, key, hash, pending)
	}); err != nil {
		return err
	}
	if !e.cfg.LocalOnly {
		if err := e.remote.PutMakingBucket(ctx, p, e.cfg.Bucket, key); err != nil {
			return fmt.Errorf("nebula s3 put %s: %w", key, err)
		}
		_ = e.markSynced(key, hash)
	}
	e.markKeep()
	return nil
}

// DeleteFile removes a Markdown file locally, removes it from FTS5 + records a
// durable delete outbox entry in one transaction, and deletes remotely (SO-6).
func (e *Engine) DeleteFile(ctx context.Context, key string) error {
	p, err := e.localPath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := e.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(orm.Eq("key", key)).Delete(&ftsDocRow{}).Error; err != nil {
			return err
		}
		if e.cfg.LocalOnly {
			return tx.Clauses(orm.Eq("key", key)).Delete(&syncRecordRow{}).Error
		}
		return e.upsertSyncRecordTx(tx, key, "", "delete")
	}); err != nil {
		return err
	}
	if !e.cfg.LocalOnly {
		if err := e.remote.Delete(ctx, e.cfg.Bucket, key); err != nil && !errors.Is(err, s3.ErrNotFound) {
			return fmt.Errorf("nebula s3 delete %s: %w", key, err)
		}
		_ = e.deleteSyncRecord(key)
	}
	e.markKeep()
	return nil
}

// ListFiles lists all Markdown files in the local mirror, optionally filtered by scope.
func (e *Engine) ListFiles(scopeFilter string) ([]Entry, error) {
	root := e.cfg.StoreDir()
	var entries []Entry
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			if errors.Is(walkErr, os.ErrNotExist) {
				return nil
			}
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".md") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		key := filepath.ToSlash(rel)
		scope, kind := classifyKey(key)
		if scopeFilter != "" && scopeFilter != "all" && scope != scopeFilter {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		data, _ := os.ReadFile(path)
		entries = append(entries, Entry{
			Key:   key,
			Scope: scope,
			Kind:  kind,
			Title: extractTitle(key, string(data)),
			Size:  info.Size(),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Key < entries[j].Key })
	return entries, nil
}

// ListScopes returns all discovered scopes, with global first.
func (e *Engine) ListScopes() ([]string, error) {
	files, err := e.ListFiles("")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	for _, f := range files {
		if f.Scope != "" {
			seen[f.Scope] = true
		}
	}
	var scopes []string
	for s := range seen {
		scopes = append(scopes, s)
	}
	sort.Slice(scopes, func(i, j int) bool {
		if scopes[i] == GlobalScope {
			return true
		}
		if scopes[j] == GlobalScope {
			return false
		}
		return scopes[i] < scopes[j]
	})
	return scopes, nil
}

// Reindex rebuilds the FTS5 index atomically inside one SQLite transaction (SO-6).
func (e *Engine) Reindex() error {
	files, err := e.ListFiles("")
	if err != nil {
		return err
	}
	type doc struct {
		key     string
		content string
	}
	docs := make([]doc, 0, len(files))
	for _, f := range files {
		content, err := e.ReadFile(f.Key)
		if err != nil {
			continue
		}
		docs = append(docs, doc{key: f.Key, content: content})
	}
	if err := e.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&ftsDocRow{}).Error; err != nil {
			return err
		}
		for _, d := range docs {
			if err := indexDocTx(tx, d.key, d.content); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	e.markKeep()
	return nil
}

// Sync drains pending outbox puts/deletes, reconciles missing or content-hash
// modified objects with remote storage, and reindexes transactionally (SO-4, SO-6).
func (e *Engine) Sync(ctx context.Context) (pulled, pushed int, err error) {
	if e.cfg.LocalOnly {
		return 0, 0, e.Reindex()
	}
	records, err := e.listSyncRecords()
	if err != nil {
		return 0, 0, err
	}
	if err := e.drainPendingDeletes(ctx, records); err != nil {
		return 0, 0, err
	}
	remoteKeys, err := e.remote.List(ctx, e.cfg.Bucket, "")
	if errors.Is(err, s3.ErrNotFound) {
		if err := e.remote.MakeBucket(ctx, e.cfg.Bucket); err != nil {
			return 0, 0, err
		}
		remoteKeys = nil
	} else if err != nil {
		return 0, 0, err
	}
	remoteSet := map[string]bool{}
	for _, key := range remoteKeys {
		remoteSet[key] = true
		p, pathErr := e.localPath(key)
		if pathErr != nil {
			continue
		}
		if _, statErr := os.Stat(p); errors.Is(statErr, os.ErrNotExist) {
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				return pulled, pushed, err
			}
			if err := e.remote.Get(ctx, e.cfg.Bucket, key, p); err != nil {
				return pulled, pushed, err
			}
			if body, readErr := os.ReadFile(p); readErr == nil {
				_ = e.markSynced(key, contentSHA256(string(body)))
			}
			pulled++
		}
	}
	localFiles, err := e.ListFiles("")
	if err != nil {
		return pulled, pushed, err
	}
	for _, f := range localFiles {
		p, _ := e.localPath(f.Key)
		body, readErr := os.ReadFile(p)
		if readErr != nil {
			continue
		}
		hash := contentSHA256(string(body))
		rec, known := records[f.Key]
		needsPush := !remoteSet[f.Key] || rec.PendingOp == "put" || !known || rec.ContentHash != hash
		if needsPush {
			if err := e.remote.PutMakingBucket(ctx, p, e.cfg.Bucket, f.Key); err != nil {
				return pulled, pushed, err
			}
			_ = e.markSynced(f.Key, hash)
			pushed++
		}
	}
	return pulled, pushed, e.Reindex()
}

func (e *Engine) drainPendingDeletes(ctx context.Context, records map[string]syncRecordRow) error {
	for key, rec := range records {
		if rec.PendingOp != "delete" {
			continue
		}
		if err := e.remote.Delete(ctx, e.cfg.Bucket, key); err != nil && !errors.Is(err, s3.ErrNotFound) {
			return err
		}
		_ = e.deleteSyncRecord(key)
		delete(records, key)
	}
	return nil
}

// Remember records an explicit durable observation in the chosen scope's inbox.
// Keys are derived deterministically from scope, sourceAgent, and text so retries
// are idempotent (SO-7).
func (e *Engine) Remember(ctx context.Context, scope, sourceAgent, text string) (string, error) {
	text = strings.TrimSpace(text)
	if text == "" {
		return "", errors.New("remember text is empty")
	}
	if scope == "" {
		scope = GlobalScope
	}
	if sourceAgent == "" {
		sourceAgent = "operator"
	}
	now := time.Now().UTC()
	id := fmt.Sprintf("note-%s", shortHash(scope+"|"+sourceAgent+"|"+text))
	key := fmt.Sprintf("%s/observations/_inbox/%s.md", scope, id)
	body := fmt.Sprintf("---\nsource: %s\ncreated_at: %s\nkind: explicit\n---\n\n# Note\n\n%s\n",
		sourceAgent, now.Format(time.RFC3339), text)
	if err := e.WriteFile(ctx, key, body); err != nil {
		return "", err
	}
	if err := e.RegenerateScopeIndex(ctx, scope); err != nil {
		return key, err
	}
	return key, nil
}

// Forget removes an exact key or deletes every topic/inbox entry matching query.
func (e *Engine) Forget(ctx context.Context, target, scopeFilter string) ([]string, error) {
	target = strings.TrimSpace(target)
	if target == "" {
		return nil, errors.New("forget target is empty")
	}
	if _, err := e.ReadFile(target); err == nil {
		if err := e.DeleteFile(ctx, target); err != nil {
			return nil, err
		}
		sc, _ := classifyKey(target)
		if sc != "" {
			_ = e.RegenerateScopeIndex(ctx, sc)
		}
		return []string{target}, nil
	}
	hits, err := e.Search(target, scopeFilter, 20)
	if err != nil {
		return nil, err
	}
	var removed []string
	touchedScopes := map[string]bool{}
	for _, h := range hits {
		if err := e.DeleteFile(ctx, h.Key); err != nil {
			return removed, err
		}
		removed = append(removed, h.Key)
		if h.Scope != "" {
			touchedScopes[h.Scope] = true
		}
	}
	for sc := range touchedScopes {
		_ = e.RegenerateScopeIndex(ctx, sc)
	}
	return removed, nil
}

// RegenerateScopeIndex builds a bounded MEMORY.md listing topics and recent inbox notes.
func (e *Engine) RegenerateScopeIndex(ctx context.Context, scope string) error {
	files, err := e.ListFiles(scope)
	if err != nil {
		return err
	}
	var topics, inbox []Entry
	for _, f := range files {
		switch f.Kind {
		case "topic":
			topics = append(topics, f)
		case "inbox":
			inbox = append(inbox, f)
		}
	}
	var b strings.Builder
	fmt.Fprintf(&b, "# Memory Index (%s)\n\n", scope)
	if len(topics) > 0 {
		b.WriteString("## Topics\n")
		for _, t := range topics {
			summary := firstSentenceSummary(e, t.Key)
			line := fmt.Sprintf("- [%s](%s): %s\n", t.Title, t.Key, summary)
			if b.Len()+len(line) > e.cfg.IndexMaxBytes {
				break
			}
			b.WriteString(line)
		}
		b.WriteString("\n")
	}
	if len(inbox) > 0 {
		b.WriteString("## Recent Unconsolidated Notes\n")
		start := 0
		if len(inbox) > 8 {
			start = len(inbox) - 8
		}
		for _, ob := range inbox[start:] {
			summary := firstSentenceSummary(e, ob.Key)
			line := fmt.Sprintf("- `%s`: %s\n", ob.Key, summary)
			if b.Len()+len(line) > e.cfg.IndexMaxBytes {
				break
			}
			b.WriteString(line)
		}
	}
	return e.WriteFile(ctx, scope+"/MEMORY.md", b.String())
}

func firstSentenceSummary(e *Engine, key string) string {
	raw, err := e.ReadFile(key)
	if err != nil {
		return ""
	}
	lines := strings.Split(stripFrontmatter(raw), "\n")
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		t = strings.TrimLeft(t, "-* ")
		if len(t) > 140 {
			t = t[:137] + "..."
		}
		return t
	}
	return ""
}

func stripFrontmatter(s string) string {
	if !strings.HasPrefix(s, "---\n") {
		return s
	}
	idx := strings.Index(s[4:], "\n---\n")
	if idx < 0 {
		return s
	}
	return s[4+idx+5:]
}

// WorkspaceScopeForDir resolves cwd to its canonical workspace scope, or reuses
// a single existing workspace scope with the same repo slug (e.g. imported from Grok).
func (e *Engine) WorkspaceScopeForDir(cwd string) string {
	ws := ResolveWorkspaceScope(cwd)
	if ws == "" {
		return ""
	}
	scopes, err := e.ListScopes()
	if err != nil {
		return ws
	}
	for _, sc := range scopes {
		if sc == ws {
			return ws
		}
	}
	prefix := workspaceSlugPrefix(ws)
	if prefix == "" {
		return ws
	}
	var match string
	for _, sc := range scopes {
		if strings.HasPrefix(sc, prefix) {
			if match != "" {
				return ws // ambiguous, stick to canonical
			}
			match = sc
		}
	}
	if match != "" {
		return match
	}
	return ws
}

func workspaceSlugPrefix(ws string) string {
	idx := strings.LastIndex(ws, "-")
	if idx <= len("workspaces/") {
		return ""
	}
	return ws[:idx+1]
}

// RenderIndex returns the bounded combined global + workspace index for session startup.
func (e *Engine) RenderIndex(cwd string) (string, error) {
	var parts []string
	if globalMD, err := e.ReadFile(GlobalScope + "/MEMORY.md"); err == nil && strings.TrimSpace(globalMD) != "" {
		parts = append(parts, strings.TrimSpace(globalMD))
	}
	if ws := e.WorkspaceScopeForDir(cwd); ws != "" {
		if wsMD, err := e.ReadFile(ws + "/MEMORY.md"); err == nil && strings.TrimSpace(wsMD) != "" {
			parts = append(parts, strings.TrimSpace(wsMD))
		}
	}
	out := strings.Join(parts, "\n\n---\n\n")
	if len(out) > e.cfg.IndexMaxBytes {
		out = out[:e.cfg.IndexMaxBytes] + "\n\n...(truncated; use `l337 search` or `memory_search` for more)\n"
	}
	return out, nil
}

// Status returns a summary of scopes, counts, and agent cursors.
func (e *Engine) Status() (StatusReport, error) {
	scopes, err := e.ListScopes()
	if err != nil {
		return StatusReport{}, err
	}
	report := StatusReport{
		DataDir:      e.cfg.DataDir,
		Bucket:       e.cfg.Bucket,
		LocalOnly:    e.cfg.LocalOnly,
		AgentCursors: map[string]int{},
	}
	for _, sc := range scopes {
		files, err := e.ListFiles(sc)
		if err != nil {
			return StatusReport{}, err
		}
		sum := ScopeSummary{Scope: sc}
		for _, f := range files {
			switch f.Kind {
			case "topic":
				sum.Topics++
			case "inbox":
				sum.Inbox++
			case "archive":
				sum.Archive++
			}
		}
		if t, ok, _ := e.lastDreamTime(sc); ok {
			sum.LastDream = t.Format(time.RFC3339)
		}
		report.Scopes = append(report.Scopes, sum)
	}
	if counts, err := e.cursorCounts(); err == nil {
		report.AgentCursors = counts
	}
	return report, nil
}
