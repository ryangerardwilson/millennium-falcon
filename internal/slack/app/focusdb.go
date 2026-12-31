package app

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const focusDatabaseName = "tesseract-slack"

type focusMetaRow struct {
	ID    int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Key   string `gorm:"column:key;not null"`
	Value string `gorm:"column:value"`
}

func (focusMetaRow) TableName() string { return "meta" }

type focusReadRow struct {
	ID        int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Preset    string `gorm:"column:preset;not null;uniqueIndex:focus_read_message,priority:1"`
	MessageID string `gorm:"column:message_id;not null;uniqueIndex:focus_read_message,priority:2"`
}

func (focusReadRow) TableName() string { return "focus_read" }

type focusTeamRow struct {
	ID     int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Preset string `gorm:"column:preset;not null"`
	URL    string `gorm:"column:url;not null"`
	TeamID string `gorm:"column:team_id"`
}

func (focusTeamRow) TableName() string { return "focus_team" }

func productionStateDir() string {
	return filepath.Join(stateHome(), "tesseract", "slack")
}

func stateHome() string {
	if dir := os.Getenv("XDG_STATE_HOME"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "/tmp"
	}
	return filepath.Join(home, ".local", "state")
}

func focusExists(dir string) bool {
	_ = dir
	path := dbFile(focusDatabaseName)
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || info.Size() == 0 {
		return false
	}
	db, err := orm.OpenSQLite(path)
	if err != nil {
		return false
	}
	defer func() { _ = orm.Close(db) }()
	return db.Migrator().HasTable(&focusMetaRow{})
}

func loadFocus(dir string) (focusState, error) {
	focus, ok, err := readFocusDB(dir)
	if errors.Is(err, errNotFound) {
		return importFocusJSON(dir)
	}
	if err != nil {
		return focusState{}, err
	}
	if !ok {
		return focusState{}, os.ErrNotExist
	}
	if focus.Read == nil {
		focus.Read = []focusRead{}
	}
	return focus, nil
}

func importFocusJSON(dir string) (focusState, error) {
	for _, path := range focusJSONCandidates(dir) {
		raw, readErr := os.ReadFile(path)
		if readErr != nil {
			if os.IsNotExist(readErr) {
				continue
			}
			return focusState{}, readErr
		}
		var parsed focusState
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return focusState{}, err
		}
		if parsed.Read == nil {
			parsed.Read = []focusRead{}
		}
		if err := saveFocus(dir, parsed); err != nil {
			return focusState{}, err
		}
		return parsed, nil
	}
	return focusState{}, os.ErrNotExist
}

func focusJSONCandidates(dir string) []string {
	return []string{filepath.Join(dir, "focus.json")}
}

func openFocusORM(dir string) (*gorm.DB, string, error) {
	if err := ensureFocusDB(dir); err != nil {
		return nil, "", err
	}
	path := dbFile(focusDatabaseName)
	db, err := orm.OpenSQLite(path)
	if err != nil {
		return nil, "", err
	}
	return db, path, nil
}

func saveFocus(dir string, focus focusState) error {
	db, path, err := openFocusORM(dir)
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if focus.Read == nil {
		focus.Read = []focusRead{}
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&focusReadRow{}).Error; err != nil {
			return err
		}
		if err := tx.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&focusTeamRow{}).Error; err != nil {
			return err
		}
		if err := tx.Clauses(orm.IN("key", "since", "after")).Delete(&focusMetaRow{}).Error; err != nil {
			return err
		}
		if err := tx.Create(&focusMetaRow{Key: "since", Value: focus.Since}).Error; err != nil {
			return err
		}
		if err := tx.Create(&focusMetaRow{Key: "after", Value: focus.After}).Error; err != nil {
			return err
		}
		for _, row := range focus.Read {
			rec := focusReadRow{Preset: row.Preset, MessageID: row.MessageID}
			if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
				return err
			}
		}
		for _, team := range focus.Teams {
			rec := focusTeamRow{Preset: team.Preset, URL: team.URL, TeamID: team.TeamID}
			if err := tx.Create(&rec).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	wakeBackup(path)
	return nil
}

func readFocusDB(dir string) (focusState, bool, error) {
	_ = dir
	path := dbFile(focusDatabaseName)
	if err := restoreFocus(path); err != nil {
		return focusState{}, false, err
	}
	db, err := orm.OpenSQLite(path)
	if err != nil {
		return focusState{}, false, err
	}
	defer func() { _ = orm.Close(db) }()
	if !db.Migrator().HasTable(&focusMetaRow{}) {
		return focusState{}, false, nil
	}
	var meta []focusMetaRow
	if err := db.Clauses(orm.IN("key", "since", "after")).Find(&meta).Error; err != nil {
		return focusState{}, false, err
	}
	var reads []focusReadRow
	if err := db.Clauses(orm.OrderAsc("id")).Limit(5000).Find(&reads).Error; err != nil {
		return focusState{}, false, err
	}
	var teams []focusTeamRow
	if err := db.Clauses(orm.OrderAsc("id")).Limit(500).Find(&teams).Error; err != nil {
		return focusState{}, false, err
	}
	if len(meta) == 0 && len(reads) == 0 && len(teams) == 0 {
		return focusState{}, false, nil
	}
	focus := focusState{Read: []focusRead{}}
	for _, row := range meta {
		switch row.Key {
		case "since":
			focus.Since = row.Value
		case "after":
			focus.After = row.Value
		}
	}
	for _, row := range reads {
		focus.Read = append(focus.Read, focusRead{Preset: row.Preset, MessageID: row.MessageID})
	}
	for _, team := range teams {
		focus.Teams = append(focus.Teams, focusTeam{Preset: team.Preset, URL: team.URL, TeamID: team.TeamID})
	}
	return focus, true, nil
}

var preparedDB sync.Map

func ensureFocusDB(dir string) error {
	_ = dir
	path := dbFile(focusDatabaseName)
	if _, ok := preparedDB.Load(path); ok {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := restoreFocus(path); err != nil && !errors.Is(err, errNotFound) {
			return err
		}
	}
	db, err := orm.OpenSQLite(path)
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := orm.Migrate(db, orm.Migration{
		Version: "001_slack_focus",
		Apply: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable(&focusReadRow{}) && !tx.Migrator().HasIndex(&focusReadRow{}, "focus_read_message") {
				if err := dedupeFocusReadsTx(tx); err != nil {
					return err
				}
			}
			return tx.AutoMigrate(&focusMetaRow{}, &focusReadRow{}, &focusTeamRow{})
		},
	}); err != nil {
		return err
	}
	_ = os.Chmod(path, 0o600)
	preparedDB.Store(path, true)
	return nil
}

func dedupeFocusReadsTx(tx *gorm.DB) error {
	var rows []focusReadRow
	if err := tx.Clauses(orm.OrderAsc("id")).Find(&rows).Error; err != nil {
		return err
	}
	seen := map[string]bool{}
	var dropIDs []any
	for _, r := range rows {
		k := r.Preset + "\x00" + r.MessageID
		if seen[k] {
			dropIDs = append(dropIDs, r.ID)
			continue
		}
		seen[k] = true
	}
	if len(dropIDs) == 0 {
		return nil
	}
	return tx.Clauses(orm.IN("id", dropIDs...)).Delete(&focusReadRow{}).Error
}

func addRead(dir, preset, messageID string) error {
	db, path, err := openFocusORM(dir)
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	rec := focusReadRow{Preset: preset, MessageID: messageID}
	if err := db.Clauses(clause.OnConflict{DoNothing: true}).Create(&rec).Error; err != nil {
		return err
	}
	wakeBackup(path)
	return nil
}
