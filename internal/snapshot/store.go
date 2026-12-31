package snapshot

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const databaseName = "tesseract"

const legacyDatabaseName = "tm"

type savedSnapshotDBRow struct {
	ID         int64 `gorm:"column:id;primaryKey"`
	Version    int   `gorm:"column:version;not null"`
	CapturedAt int64 `gorm:"column:captured_at;not null"`
}

func (savedSnapshotDBRow) TableName() string { return "saved_snapshot" }

type sessionRow struct {
	ID                   int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	Name                 string `gorm:"column:name;not null;uniqueIndex" json:"name"`
	Position             int    `gorm:"column:position;not null" json:"position"`
	LastAccessed         *int64 `gorm:"column:last_accessed" json:"last_accessed"`
	ActiveWindowPosition int    `gorm:"column:active_window_position;not null" json:"active_window_position"`
}

func (sessionRow) TableName() string { return "session_snapshot" }

type windowRow struct {
	ID                 int64  `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	SessionID          int64  `gorm:"column:session_id;not null" json:"session_id"`
	Position           int    `gorm:"column:position;not null" json:"position"`
	Name               string `gorm:"column:name;not null" json:"name"`
	Layout             string `gorm:"column:layout;not null" json:"layout"`
	ActivePanePosition int    `gorm:"column:active_pane_position;not null" json:"active_pane_position"`
}

func (windowRow) TableName() string { return "window_snapshot" }

type paneRow struct {
	ID           int64   `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	WindowID     int64   `gorm:"column:window_id;not null" json:"window_id"`
	Position     int     `gorm:"column:position;not null" json:"position"`
	CWD          string  `gorm:"column:cwd;not null" json:"cwd"`
	Kind         string  `gorm:"column:kind;not null" json:"kind"`
	ResumeID     *string `gorm:"column:resume_id" json:"resume_id"`
	CodexProfile *string `gorm:"column:codex_profile" json:"codex_profile"`
	Screen       *string `gorm:"column:screen" json:"screen"`
	HarnessID    *string `gorm:"column:harness_session_id" json:"harness_session_id"`
	Worktree     *string `gorm:"column:worktree" json:"worktree"`
	ScratchDir   *string `gorm:"column:scratch_dir" json:"scratch_dir"`
	Leases       *string `gorm:"column:leases" json:"leases"`
	PeerID       *string `gorm:"column:peer_id" json:"peer_id"`
}

func (paneRow) TableName() string { return "pane_snapshot" }

type sessionAgentDBRow struct {
	SessionID  int64  `gorm:"column:session_id;primaryKey"`
	WasWorking int64  `gorm:"column:was_working;not null;default:0"`
	SettledAt  *int64 `gorm:"column:settled_at"`
	SeenAt     *int64 `gorm:"column:seen_at"`
	RestoredAt *int64 `gorm:"column:restored_at"`
}

func (sessionAgentDBRow) TableName() string { return "session_agent" }

func openDB(home string) (string, error) {
	_ = home
	path := dbFile(databaseName)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return "", err
	}
	if err := migrateLegacyDatabase(path); err != nil {
		return "", err
	}
	if err := ensure(path); err != nil {
		return "", err
	}
	return path, nil
}

func migrateLegacyDatabase(path string) error {
	if err := adoptSQLite(filepath.Dir(path), legacyDatabaseName, path); err != nil {
		return fmt.Errorf("Unable to move the tm sqlite database: %w", err)
	}
	return nil
}

func importLegacySnapshot(home, dbPath string) error {
	imported, err := snapshotSaved(dbPath)
	if err != nil {
		return fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	if imported {
		return nil
	}
	count, err := sessionCount(dbPath)
	if err != nil {
		return fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	if count > 0 {
		return nil
	}
	data, err := os.ReadFile(Path(home))
	if err != nil && os.IsNotExist(err) {
		data, err = os.ReadFile(filepath.Join(home, ".tm", "state", FileName))
	}
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	var saved SavedSnapshot
	if err := json.Unmarshal(data, &saved); err != nil {
		return fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	if saved.Version != Version {
		return fmt.Errorf("Unable to read saved sessions: unsupported snapshot version %d", saved.Version)
	}
	if err := replaceSnapshot(dbPath, &saved); err != nil {
		return fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	return nil
}

// replaceSnapshot saves snapshot atomically through internal/core/orm (DA-1..DA-3, DA-10).
// Surviving sessions keep their row id so session_agent activity stays attached.
func replaceSnapshot(dbPath string, snapshot *SavedSnapshot) error {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()

	if err := db.Transaction(func(tx *gorm.DB) error {
		header := savedSnapshotDBRow{ID: 1, Version: snapshot.Version, CapturedAt: snapshot.CapturedAt}
		if err := tx.Clauses(orm.Upsert([]string{"id"}, []string{"version", "captured_at"})).Create(&header).Error; err != nil {
			return err
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&windowRow{}).Error; err != nil {
			return err
		}
		return writeSnapshotTreeTx(tx, snapshot)
	}); err != nil {
		return err
	}
	count, err := sessionCount(dbPath)
	if err != nil || count == 0 {
		return err
	}
	publishObject(dbPath, databaseName)
	return nil
}

func writeSnapshotTreeTx(tx *gorm.DB, snapshot *SavedSnapshot) error {
	if len(snapshot.Sessions) == 0 {
		return tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&sessionRow{}).Error
	}
	keepNames := make(map[string]bool, len(snapshot.Sessions))
	for _, s := range snapshot.Sessions {
		keepNames[s.Name] = true
	}
	var existing []sessionRow
	if err := tx.Find(&existing).Error; err != nil {
		return err
	}
	var dropIDs []any
	for _, r := range existing {
		if !keepNames[r.Name] {
			dropIDs = append(dropIDs, r.ID)
		}
	}
	if len(dropIDs) > 0 {
		if err := tx.Clauses(orm.IN("id", dropIDs...)).Delete(&sessionRow{}).Error; err != nil {
			return err
		}
	}
	for pos, s := range snapshot.Sessions {
		if err := upsertSessionAndChildrenTx(tx, pos, s); err != nil {
			return err
		}
	}
	return nil
}

func upsertSessionAndChildrenTx(tx *gorm.DB, pos int, s SessionSnapshot) error {
	row := sessionRow{
		Name:                 s.Name,
		Position:             pos,
		ActiveWindowPosition: s.ActiveWindowPosition,
		LastAccessed:         intPtrOrNil(s.LastAccessed),
	}
	if err := tx.Clauses(orm.Upsert(
		[]string{"name"},
		[]string{"position", "active_window_position", "last_accessed"},
	)).Create(&row).Error; err != nil {
		return err
	}
	var saved sessionRow
	if err := tx.Clauses(orm.Eq("name", s.Name)).First(&saved).Error; err != nil {
		return err
	}
	for wPos, w := range s.Windows {
		wRow := windowRow{
			SessionID:          saved.ID,
			Position:           wPos,
			Name:               w.Name,
			Layout:             w.Layout,
			ActivePanePosition: w.ActivePanePosition,
		}
		if err := tx.Create(&wRow).Error; err != nil {
			return err
		}
		for pPos, p := range w.Panes {
			pRow := paneRow{
				WindowID:     wRow.ID,
				Position:     pPos,
				CWD:          p.CWD,
				Kind:         p.Kind,
				ResumeID:     strPtrOrNil(p.ResumeID),
				CodexProfile: strPtrOrNil(p.CodexProfile),
				Screen:       strPtrOrNil(p.Screen),
				HarnessID:    strPtrOrNil(p.HarnessSessionID),
				Worktree:     strPtrOrNil(p.Worktree),
				ScratchDir:   strPtrOrNil(p.ScratchDir),
				Leases:       leasesPtrOrNil(p.Leases),
				PeerID:       strPtrOrNil(p.PeerID),
			}
			if err := tx.Create(&pRow).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func readSavedSnapshot(dbPath string) (*SavedSnapshot, error) {
	version, capturedAt, hasHeader, err := readHeader(dbPath)
	if err != nil {
		return nil, err
	}
	sessions, err := readSessions(dbPath)
	if err != nil {
		return nil, err
	}
	if !hasHeader && len(sessions) == 0 {
		return nil, nil
	}
	if !hasHeader {
		return nil, fmt.Errorf("Unable to read saved sessions: missing snapshot header")
	}
	if version != Version {
		return nil, fmt.Errorf("Unable to read saved sessions: unsupported snapshot version %d", version)
	}
	return &SavedSnapshot{
		Version:    version,
		CapturedAt: capturedAt,
		Sessions:   sessions,
	}, nil
}

func readHeader(dbPath string) (int, int64, bool, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return 0, 0, false, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	defer func() { _ = orm.Close(db) }()
	var row savedSnapshotDBRow
	err = db.Clauses(orm.Eq("id", 1)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return 0, 0, false, nil
	}
	if err != nil {
		return 0, 0, false, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	return row.Version, row.CapturedAt, true, nil
}

func readSessions(dbPath string) ([]SessionSnapshot, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return nil, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	defer func() { _ = orm.Close(db) }()

	var sessions []sessionRow
	if err := db.Clauses(orm.OrderAsc("position", "id")).Limit(500).Find(&sessions).Error; err != nil {
		return nil, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	var windows []windowRow
	if err := db.Clauses(orm.OrderAsc("session_id", "position")).Limit(2000).Find(&windows).Error; err != nil {
		return nil, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	var panes []paneRow
	if err := db.Clauses(orm.OrderAsc("window_id", "position")).Limit(5000).Find(&panes).Error; err != nil {
		return nil, fmt.Errorf("Unable to read saved sessions: %w", err)
	}
	panesByWindow := map[int64][]PaneSnapshot{}
	for _, row := range panes {
		pane, err := paneFromRow(row)
		if err != nil {
			return nil, fmt.Errorf("Unable to read saved sessions: %w", err)
		}
		panesByWindow[row.WindowID] = append(panesByWindow[row.WindowID], pane)
	}
	windowsBySession := map[int64][]WindowSnapshot{}
	for _, row := range windows {
		windowsBySession[row.SessionID] = append(windowsBySession[row.SessionID], WindowSnapshot{
			Name:               row.Name,
			Layout:             row.Layout,
			ActivePanePosition: row.ActivePanePosition,
			Panes:              panesByWindow[row.ID],
		})
	}
	out := make([]SessionSnapshot, 0, len(sessions))
	for _, row := range sessions {
		out = append(out, SessionSnapshot{
			Name:                 row.Name,
			LastAccessed:         derefInt(row.LastAccessed),
			ActiveWindowPosition: row.ActiveWindowPosition,
			Windows:              windowsBySession[row.ID],
		})
	}
	return out, nil
}

func paneFromRow(row paneRow) (PaneSnapshot, error) {
	pane := PaneSnapshot{
		CWD:              row.CWD,
		Kind:             row.Kind,
		ResumeID:         deref(row.ResumeID),
		CodexProfile:     deref(row.CodexProfile),
		Screen:           deref(row.Screen),
		HarnessSessionID: deref(row.HarnessID),
		PeerID:           deref(row.PeerID),
		Worktree:         deref(row.Worktree),
		ScratchDir:       deref(row.ScratchDir),
	}
	if row.Leases != nil {
		if err := json.Unmarshal([]byte(*row.Leases), &pane.Leases); err != nil {
			return PaneSnapshot{}, fmt.Errorf("pane leases: %w", err)
		}
	}
	return pane, nil
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func sessionCount(dbPath string) (int, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return 0, err
	}
	defer func() { _ = orm.Close(db) }()
	var n int64
	if err := db.Model(&sessionRow{}).Count(&n).Error; err != nil {
		return 0, err
	}
	return int(n), nil
}

func snapshotSaved(dbPath string) (bool, error) {
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		return false, err
	}
	defer func() { _ = orm.Close(db) }()
	var n int64
	if err := db.Model(&savedSnapshotDBRow{}).Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func ensure(dbPath string) error {
	if err := prepareAppDB(dbPath, databaseName, ormText(), preferLocalSnapshot); err != nil {
		return err
	}
	if err := linkTablesByID(dbPath); err != nil {
		return err
	}
	return upgradePaneSnapshot(dbPath)
}

func preferLocalSnapshot(localPath, remotePath string) bool {
	_, localAt, localHas, localErr := readHeader(localPath)
	if localErr != nil || !localHas {
		return false
	}
	_, remoteAt, remoteHas, remoteErr := readHeader(remotePath)
	if remoteErr != nil || !remoteHas {
		return true
	}
	return localAt > remoteAt
}

func intPtrOrNil(v int64) *int64 {
	if v == 0 {
		return nil
	}
	return &v
}

func strPtrOrNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func leasesPtrOrNil(leases []Lease) *string {
	if len(leases) == 0 {
		return nil
	}
	data, _ := json.Marshal(leases)
	s := string(data)
	return &s
}
