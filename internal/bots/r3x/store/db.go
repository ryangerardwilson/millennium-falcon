package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const maxListLimit = 500

// JobStatus enumerates valid YouTube download job lifecycle states (DM-5, DM-6, TY-7).
type JobStatus string

const (
	StatusQueued    JobStatus = "queued"
	StatusClaimed   JobStatus = "claimed"
	StatusRunning   JobStatus = "running"
	StatusDone      JobStatus = "done"
	StatusFailed    JobStatus = "failed"
	StatusCancelled JobStatus = "cancelled"
)

type downloadRow struct {
	ID        string  `gorm:"column:id;primaryKey"`
	URL       string  `gorm:"column:url;not null"`
	Title     string  `gorm:"column:title;not null"`
	DestDir   string  `gorm:"column:dest_dir;not null"`
	Filename  string  `gorm:"column:filename;not null"`
	Status    string  `gorm:"column:status;not null;index:idx_downloads_status_created,priority:1;check:downloads_status_chk,status IN ('queued','claimed','running','done','failed','cancelled')"`
	Percent   float64 `gorm:"column:percent;not null;default:0;check:downloads_percent_chk,percent >= 0 AND percent <= 100"`
	Speed     string  `gorm:"column:speed;not null;default:''"`
	ETA       string  `gorm:"column:eta;not null;default:''"`
	Error     string  `gorm:"column:error;not null;default:''"`
	PID       int     `gorm:"column:pid;not null;default:0;check:downloads_pid_chk,pid >= 0"`
	CreatedAt string  `gorm:"column:created_at;not null;index:idx_downloads_status_created,priority:2"`
	UpdatedAt string  `gorm:"column:updated_at;not null"`
}

func (downloadRow) TableName() string { return "downloads" }

type settingRow struct {
	Key   string `gorm:"column:key;primaryKey"`
	Value string `gorm:"column:value;not null"`
}

func (settingRow) TableName() string { return "settings" }

// Job is one YouTube audio download. Status is queued, claimed, running, done, failed, or cancelled.
type Job struct {
	ID        string  `json:"id"`
	URL       string  `json:"url"`
	Title     string  `json:"title"`
	DestDir   string  `json:"dest_dir"`
	Filename  string  `json:"filename"`
	Status    string  `json:"status"`
	Percent   float64 `json:"percent"`
	Speed     string  `json:"speed"`
	ETA       string  `json:"eta"`
	Error     string  `json:"error"`
	PID       int     `json:"pid"`
	CreatedAt string  `json:"created_at"`
	UpdatedAt string  `json:"updated_at"`
}

// DB is the application sqlite file accessed through internal/core/orm.
// When sync is set, nebula keep stores a durable backup copy.
type DB struct {
	path string
	sync bool
	gorm *gorm.DB
}

func Open() (*DB, error) {
	path, syncRemote := locate()
	return openAt(path, syncRemote)
}

func openAt(path string, syncRemote bool) (*DB, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	if err := ensureFile(path, syncRemote); err != nil {
		return nil, err
	}
	gdb, err := orm.OpenSQLite(path)
	if err != nil {
		return nil, err
	}
	if err := orm.Migrate(gdb, orm.Migration{
		Version: "001_r3x_downloads_settings",
		Apply: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&downloadRow{}, &settingRow{})
		},
	}); err != nil {
		_ = orm.Close(gdb)
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = orm.Close(gdb)
		return nil, err
	}
	return &DB{path: path, sync: syncRemote, gorm: gdb}, nil
}

// Close releases the underlying SQLite connection handle.
func (db *DB) Close() error {
	if db == nil {
		return nil
	}
	return orm.Close(db.gorm)
}

// IsBusy reports that sqlite gave up while another process held the database.
func IsBusy(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "database is locked") || strings.Contains(msg, "sqlite_busy")
}

// ensureFile makes a missing database file. The runtime file comes back
// through nebula keep, which makes an empty one only when no backup exists.
func ensureFile(path string, syncRemote bool) error {
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		return err
	}
	if !syncRemote || keepSkipped() {
		return os.WriteFile(path, nil, 0o600)
	}
	if err := keepRestore(path); err != nil {
		return err
	}
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("nebula keep restore %s: no file", keepName)
	}
	return nil
}

func FilePath() string {
	path, _ := locate()
	return path
}

func locate() (string, bool) {
	if path := os.Getenv("MUSICA_DB"); path != "" {
		return path, false
	}
	if root := os.Getenv("SQLX_ROOT"); root != "" {
		return filepath.Join(root, "data", "musica.sqlite"), false
	}
	base := os.Getenv("XDG_RUNTIME_DIR")
	if base == "" {
		base = filepath.Join("/dev/shm", fmt.Sprintf("musica-%d", os.Getuid()))
	} else {
		base = filepath.Join(base, "musica")
	}
	return filepath.Join(base, "musica.sqlite"), true
}

func (db *DB) publish() {
	if db == nil || !db.sync {
		return
	}
	_ = keepMark(db.path)
}

func rowToJob(r downloadRow) Job {
	return Job{
		ID:        r.ID,
		URL:       r.URL,
		Title:     r.Title,
		DestDir:   r.DestDir,
		Filename:  r.Filename,
		Status:    r.Status,
		Percent:   r.Percent,
		Speed:     r.Speed,
		ETA:       r.ETA,
		Error:     r.Error,
		PID:       r.PID,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

func (db *DB) InsertJob(url, title, destDir, filename string) (Job, error) {
	now := stamp()
	row := downloadRow{
		ID:        fmt.Sprintf("%d", time.Now().UnixNano()),
		URL:       url,
		Title:     title,
		DestDir:   destDir,
		Filename:  filename,
		Status:    string(StatusQueued),
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := db.gorm.Create(&row).Error; err != nil {
		return Job{}, err
	}
	db.publish()
	return rowToJob(row), nil
}

func (db *DB) List() ([]Job, error) {
	var rows []downloadRow
	if err := db.gorm.Clauses(orm.OrderAsc("created_at")).Limit(maxListLimit).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Job, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToJob(r))
	}
	return out, nil
}

func (db *DB) Get(id string) (Job, bool, error) {
	var row downloadRow
	err := db.gorm.Clauses(orm.Eq("id", id)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	return rowToJob(row), true, nil
}

func (db *DB) MarkProgress(id string, percent float64, speed, eta string) error {
	return db.gorm.Model(&downloadRow{}).
		Clauses(orm.Eq("id", id)).
		Updates(map[string]any{
			"percent":    percent,
			"speed":      speed,
			"eta":        eta,
			"updated_at": stamp(),
		}).Error
}

func (db *DB) SetPID(id string, pid int) error {
	if pid < 0 {
		return fmt.Errorf("invalid pid %d", pid)
	}
	return db.gorm.Model(&downloadRow{}).
		Clauses(orm.Eq("id", id)).
		Updates(map[string]any{
			"pid":        pid,
			"status":     string(StatusRunning),
			"updated_at": stamp(),
		}).Error
}

func (db *DB) MarkStatus(id, status, errText string) error {
	if err := db.gorm.Model(&downloadRow{}).
		Clauses(orm.Eq("id", id)).
		Updates(map[string]any{
			"status":     status,
			"error":      errText,
			"updated_at": stamp(),
		}).Error; err != nil {
		return err
	}
	db.publish()
	return nil
}

// ClaimNext atomically transitions the oldest queued download to status='claimed'
// in one transaction (replacing the legacy pid=-1 sentinel, DM-6, DA-10).
func (db *DB) ClaimNext() (Job, bool, error) {
	var claimed downloadRow
	var ok bool
	err := db.gorm.Transaction(func(tx *gorm.DB) error {
		err := tx.Clauses(
			orm.Eq("status", string(StatusQueued)),
			orm.OrderAsc("created_at"),
		).First(&claimed).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		now := stamp()
		res := tx.Model(&downloadRow{}).
			Clauses(orm.Eq("id", claimed.ID), orm.Eq("status", string(StatusQueued))).
			Updates(map[string]any{
				"status":     string(StatusClaimed),
				"pid":        0,
				"updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return nil
		}
		claimed.Status = string(StatusClaimed)
		claimed.PID = 0
		claimed.UpdatedAt = now
		ok = true
		return nil
	})
	if err != nil || !ok {
		return Job{}, false, err
	}
	return rowToJob(claimed), true, nil
}

// RequeueDead resets claimed/running jobs whose worker process is no longer alive
// in a single batched update inside one transaction (DA-8, DA-10).
func (db *DB) RequeueDead() error {
	return db.gorm.Transaction(func(tx *gorm.DB) error {
		var rows []downloadRow
		if err := tx.Clauses(orm.IN("status", string(StatusRunning), string(StatusClaimed))).
			Limit(maxListLimit).
			Find(&rows).Error; err != nil {
			return err
		}
		deadIDs := make([]any, 0, len(rows))
		for _, r := range rows {
			if !processAlive(r.PID) {
				deadIDs = append(deadIDs, r.ID)
			}
		}
		if len(deadIDs) == 0 {
			return nil
		}
		return tx.Model(&downloadRow{}).
			Clauses(orm.IN("id", deadIDs...)).
			Updates(map[string]any{
				"status":     string(StatusQueued),
				"pid":        0,
				"updated_at": stamp(),
			}).Error
	})
}

func (db *DB) PutSetting(key, value string) error {
	row := settingRow{Key: key, Value: value}
	if err := db.gorm.Clauses(orm.Upsert([]string{"key"}, []string{"value"})).Create(&row).Error; err != nil {
		return err
	}
	db.publish()
	return nil
}

func (db *DB) Setting(key string) (string, bool, error) {
	var row settingRow
	err := db.gorm.Clauses(orm.Eq("key", key)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return row.Value, true, nil
}

func RememberMusicDir(dir string) error {
	if dir == "" {
		return nil
	}
	db, err := Open()
	if err != nil {
		return err
	}
	defer func() { _ = db.Close() }()
	return db.PutSetting("music_dir", dir)
}

func SavedMusicDir() (string, bool) {
	db, err := Open()
	if err != nil {
		return "", false
	}
	defer func() { _ = db.Close() }()
	value, ok, err := db.Setting("music_dir")
	if err != nil || !ok {
		return "", false
	}
	return value, value != ""
}

func processAlive(pid int) bool {
	if pid <= 0 {
		return false
	}
	return syscall.Kill(pid, 0) == nil
}

func stamp() string {
	return time.Now().UTC().Format(time.RFC3339Nano)
}
