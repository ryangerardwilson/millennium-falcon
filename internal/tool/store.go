package tool

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const databaseName = "tesseract-tools"

type toolSettingRow struct {
	ID    int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Tool  string `gorm:"column:tool;not null;uniqueIndex:tool_setting_name,priority:1;check:tool_setting_tool_chk,tool in ('grok', 'claude', 'codex', 'agy')"`
	Name  string `gorm:"column:name;not null;uniqueIndex:tool_setting_name,priority:2"`
	Value string `gorm:"column:value;not null"`
}

func (toolSettingRow) TableName() string { return "tool_setting" }

type toolBindingRow struct {
	ID    int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Tool  string `gorm:"column:tool;not null;uniqueIndex:tool_binding_key,priority:1;check:tool_binding_tool_chk,tool in ('claude', 'codex')"`
	Scope string `gorm:"column:scope;not null;uniqueIndex:tool_binding_key,priority:2"`
	Key   string `gorm:"column:key;not null;uniqueIndex:tool_binding_key,priority:3"`
	Value string `gorm:"column:value;not null"`
}

func (toolBindingRow) TableName() string { return "tool_binding" }

type toolFileRow struct {
	ID   int64  `gorm:"column:id;primaryKey;autoIncrement"`
	Tool string `gorm:"column:tool;not null;uniqueIndex:tool_file_path,priority:1;check:tool_file_tool_chk,tool in ('vim')"`
	Path string `gorm:"column:path;not null;uniqueIndex:tool_file_path,priority:2"`
	Body string `gorm:"column:body;not null"`
}

func (toolFileRow) TableName() string { return "tool_file" }

// Record is the whole tool record.
type Record struct {
	Settings []Setting
	Bindings []Binding
}

// Setting is one tool_setting row.
type Setting struct {
	Tool  string `json:"tool"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

// Binding is one tool_binding row. Value is JSON.
type Binding struct {
	Tool  string `json:"tool"`
	Scope string `json:"scope"`
	Key   string `json:"key"`
	Value string `json:"value"`
}

// state is one tool's rows.
type state struct {
	settings map[string]string
	bindings []Binding
}

func (r Record) state(tool string) state {
	st := state{settings: map[string]string{}}
	for _, row := range r.Settings {
		if row.Tool == tool {
			st.settings[row.Name] = row.Value
		}
	}
	for _, row := range r.Bindings {
		if row.Tool == tool {
			st.bindings = append(st.bindings, row)
		}
	}
	return st
}

func (st state) empty() bool {
	return len(st.settings) == 0 && len(st.bindings) == 0
}

// toolOp is one typed mutation executed inside a single Store transaction.
type toolOp func(tx *gorm.DB) error

// Store is the opened tesseract-tools database accessed via internal/core/orm.
type Store struct {
	path string
	db   *gorm.DB
}

// Open prepares the database with versioned migrations and cleans up retired claude bindings.
func Open() (*Store, error) {
	db, path, err := appdb.OpenORM(databaseName,
		orm.Migration{
			Version: "001_tool_tables",
			Apply: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&toolSettingRow{}, &toolBindingRow{}, &toolFileRow{}); err != nil {
					return err
				}
				return widenToolCheckTx(tx)
			},
		},
	)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", databaseName, err)
	}
	store := &Store{path: path, db: db}
	var claudeBindings int64
	if err := db.Model(&toolBindingRow{}).Clauses(orm.Eq("tool", "claude")).Count(&claudeBindings).Error; err != nil {
		_ = orm.Close(db)
		return nil, err
	}
	if claudeBindings > 0 {
		if err := store.applyOps([]toolOp{func(tx *gorm.DB) error {
			return tx.Clauses(orm.Eq("tool", "claude")).Delete(&toolBindingRow{}).Error
		}}, os.Stderr); err != nil {
			_ = orm.Close(db)
			return nil, err
		}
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

// Load reads the whole record, settings by tool and name, bindings in id order.
func (s *Store) Load() (Record, error) {
	var record Record
	var sRows []toolSettingRow
	if err := s.db.Clauses(orm.OrderAsc("tool", "name")).Limit(1000).Find(&sRows).Error; err != nil {
		return record, err
	}
	for _, r := range sRows {
		record.Settings = append(record.Settings, Setting{Tool: r.Tool, Name: r.Name, Value: r.Value})
	}
	var bRows []toolBindingRow
	if err := s.db.Clauses(orm.OrderAsc("id")).Limit(1000).Find(&bRows).Error; err != nil {
		return record, err
	}
	for _, r := range bRows {
		record.Bindings = append(record.Bindings, Binding{Tool: r.Tool, Scope: r.Scope, Key: r.Key, Value: r.Value})
	}
	return record, nil
}

func (s *Store) LoadVimFiles() ([]File, error) {
	var rows []toolFileRow
	if err := s.db.Clauses(orm.Eq("tool", "vim"), orm.OrderAsc("path")).Limit(1000).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]File, 0, len(rows))
	for _, r := range rows {
		out = append(out, File{Tool: r.Tool, Path: r.Path, Body: r.Body})
	}
	return out, nil
}

func (s *Store) ReplaceVimFiles(files map[string]string, errOut io.Writer) error {
	return s.applyOps([]toolOp{func(tx *gorm.DB) error {
		if err := tx.Clauses(orm.Eq("tool", "vim")).Delete(&toolFileRow{}).Error; err != nil {
			return err
		}
		for _, path := range sortedFilePaths(files) {
			row := toolFileRow{Tool: "vim", Path: path, Body: files[path]}
			if err := tx.Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	}}, errOut)
}

func (s *Store) applyOps(ops []toolOp, errOut io.Writer) error {
	if len(ops) == 0 {
		return nil
	}
	if err := s.db.Transaction(func(tx *gorm.DB) error {
		for _, op := range ops {
			if err := op(tx); err != nil {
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

func (s *Store) publish(errOut io.Writer) {
	var sCount, bCount, fCount int64
	if err := s.db.Model(&toolSettingRow{}).Count(&sCount).Error; err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if err := s.db.Model(&toolBindingRow{}).Count(&bCount).Error; err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if err := s.db.Model(&toolFileRow{}).Count(&fCount).Error; err != nil {
		fmt.Fprintln(errOut, err)
		return
	}
	if sCount+bCount+fCount == 0 {
		return
	}
	if err := appdb.PublishObject(s.path, databaseName); err != nil {
		fmt.Fprintln(errOut, err)
	}
}

func replaceToolOp(tool string, st state) toolOp {
	return func(tx *gorm.DB) error {
		if err := tx.Clauses(orm.Eq("tool", tool)).Delete(&toolSettingRow{}).Error; err != nil {
			return err
		}
		if err := tx.Clauses(orm.Eq("tool", tool)).Delete(&toolBindingRow{}).Error; err != nil {
			return err
		}
		for _, name := range sortedNames(st.settings) {
			if err := setSettingOp(tool, name, st.settings[name])(tx); err != nil {
				return err
			}
		}
		for _, row := range st.bindings {
			if err := setBindingOp(row)(tx); err != nil {
				return err
			}
		}
		return nil
	}
}

func setSettingOp(tool, name, value string) toolOp {
	return func(tx *gorm.DB) error {
		row := toolSettingRow{Tool: tool, Name: name, Value: value}
		return tx.Clauses(orm.Upsert([]string{"tool", "name"}, []string{"value"})).Create(&row).Error
	}
}

func setBindingOp(row Binding) toolOp {
	return func(tx *gorm.DB) error {
		rec := toolBindingRow{Tool: row.Tool, Scope: row.Scope, Key: row.Key, Value: row.Value}
		return tx.Clauses(orm.Upsert([]string{"tool", "scope", "key"}, []string{"value"})).Create(&rec).Error
	}
}

func deleteBindingOp(tool, scope, key string) toolOp {
	return func(tx *gorm.DB) error {
		return tx.Clauses(orm.Eq("tool", tool), orm.Eq("scope", scope), orm.Eq("key", key)).Delete(&toolBindingRow{}).Error
	}
}

func widenToolCheckTx(tx *gorm.DB) error {
	var row struct {
		SQL string `gorm:"column:sql"`
	}
	err := tx.Table("sqlite_master").
		Select("sql").
		Clauses(orm.Eq("type", "table"), orm.Eq("name", "tool_setting")).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil || strings.Contains(row.SQL, "'agy'") {
		return err
	}
	var existing []toolSettingRow
	if err := tx.Limit(1000).Find(&existing).Error; err != nil {
		return err
	}
	if err := tx.Migrator().DropTable(&toolSettingRow{}); err != nil {
		return err
	}
	if err := tx.AutoMigrate(&toolSettingRow{}); err != nil {
		return err
	}
	for _, r := range existing {
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
	}
	return nil
}
