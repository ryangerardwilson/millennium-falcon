// Package desktop keeps the operator's desktop record: the look Omarchy
// applies and the shell plugins. The record lives in tesseract-desktop.sqlite,
// accessed through internal/appdb + internal/core/orm.
package desktop

import (
	"fmt"
	"io"
	"os"
	"sort"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const databaseName = "tesseract-desktop"

type desktopSettingRow struct {
	Name  string `gorm:"column:name;primaryKey"`
	Value string `gorm:"column:value;not null"`
}

func (desktopSettingRow) TableName() string { return "desktop_setting" }

type shellPluginRow struct {
	ID     string `gorm:"column:id;primaryKey"`
	Source string `gorm:"column:source;not null"`
}

func (shellPluginRow) TableName() string { return "shell_plugin" }

// Setting names.
const (
	settingTheme       = "theme"
	settingThemeSource = "theme_source"
	settingFont        = "font"
	settingBackground  = "background"
)

// Record is the whole desktop record.
type Record struct {
	Settings map[string]string
	Plugins  []Plugin
}

// Plugin is one shell_plugin row.
type Plugin struct {
	ID     string `json:"id"`
	Source string `json:"source"`
}

// settingChange represents one typed mutation inside a Store transaction.
type settingChange struct {
	name   string
	value  string
	remove bool
}

// Store is the opened tesseract-desktop database.
type Store struct {
	path string
	db   *gorm.DB
}

// Open prepares the database via internal/core/orm with versioned migrations
// and removes moved-to-git legacy rows (hypr_override, keyd_config).
func Open() (*Store, error) {
	db, path, err := appdb.OpenORM(databaseName,
		orm.Migration{
			Version: "001_desktop_tables",
			Apply: func(tx *gorm.DB) error {
				return tx.AutoMigrate(&desktopSettingRow{}, &shellPluginRow{})
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", databaseName, err)
	}
	store := &Store{path: path, db: db}
	if err := store.cleanupMovedToGit(os.Stderr); err != nil {
		_ = orm.Close(db)
		return nil, err
	}
	return store, nil
}

// Close releases the underlying SQLite connection handle.
func (s *Store) Close() error {
	if s == nil {
		return nil
	}
	return orm.Close(s.db)
}

func (s *Store) cleanupMovedToGit(errOut io.Writer) error {
	var hyprCount, keydCount int64
	_ = s.db.Table("sqlite_master").
		Clauses(orm.Eq("type", "table"), orm.Eq("name", "hypr_override")).
		Count(&hyprCount).Error
	_ = s.db.Model(&desktopSettingRow{}).
		Clauses(orm.Eq("name", "keyd_config")).
		Count(&keydCount).Error
	if hyprCount == 0 && keydCount == 0 {
		return nil
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		if hyprCount > 0 {
			if err := tx.Migrator().DropTable("hypr_override"); err != nil {
				return err
			}
		}
		if keydCount > 0 {
			if err := tx.Clauses(orm.Eq("name", "keyd_config")).Delete(&desktopSettingRow{}).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	s.publish(errOut)
	return nil
}

// Load reads the whole record through typed GORM queries.
func (s *Store) Load() (Record, error) {
	record := Record{Settings: map[string]string{}}
	var settings []desktopSettingRow
	if err := s.db.Clauses(orm.OrderAsc("name")).Limit(500).Find(&settings).Error; err != nil {
		return record, err
	}
	for _, row := range settings {
		record.Settings[row.Name] = row.Value
	}
	var plugins []shellPluginRow
	if err := s.db.Clauses(orm.OrderAsc("id")).Limit(500).Find(&plugins).Error; err != nil {
		return record, err
	}
	for _, row := range plugins {
		record.Plugins = append(record.Plugins, Plugin{ID: row.ID, Source: row.Source})
	}
	return record, nil
}

func (s *Store) ApplySettings(changes []settingChange, errOut io.Writer) error {
	if len(changes) == 0 {
		return nil
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, ch := range changes {
			if ch.remove {
				if err := tx.Clauses(orm.Eq("name", ch.name)).Delete(&desktopSettingRow{}).Error; err != nil {
					return err
				}
				continue
			}
			row := desktopSettingRow{Name: ch.name, Value: ch.value}
			if err := tx.Clauses(orm.Upsert([]string{"name"}, []string{"value"})).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	s.publish(errOut)
	return nil
}

func (s *Store) UpsertPlugin(id, source string, errOut io.Writer) error {
	row := shellPluginRow{ID: id, Source: source}
	if err := s.db.Clauses(orm.Upsert([]string{"id"}, []string{"source"})).Create(&row).Error; err != nil {
		return err
	}
	s.publish(errOut)
	return nil
}

func (s *Store) DeletePlugin(id string, errOut io.Writer) error {
	if err := s.db.Clauses(orm.Eq("id", id)).Delete(&shellPluginRow{}).Error; err != nil {
		return err
	}
	s.publish(errOut)
	return nil
}

func (s *Store) publish(errOut io.Writer) {
	var sCount, pCount int64
	if err := s.db.Model(&desktopSettingRow{}).Count(&sCount).Error; err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if err := s.db.Model(&shellPluginRow{}).Count(&pCount).Error; err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if sCount+pCount == 0 {
		return
	}
	if err := appdb.PublishObject(s.path, databaseName); err != nil {
		fmt.Fprintln(errOut, err)
	}
}

func listLines(record Record) []string {
	var lines []string
	names := make([]string, 0, len(record.Settings))
	for name := range record.Settings {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		lines = append(lines, "setting\t"+name+"\t"+record.Settings[name])
	}
	for _, row := range record.Plugins {
		lines = append(lines, "plugin\t"+row.ID+"\t"+row.Source)
	}
	return lines
}
