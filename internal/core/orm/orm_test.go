package orm_test

import (
	"path/filepath"
	"testing"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

type sampleItem struct {
	ID    int64  `gorm:"primaryKey;autoIncrement"`
	Key   string `gorm:"not null;uniqueIndex"`
	Value string `gorm:"not null"`
}

func (sampleItem) TableName() string { return "sample_items" }

func TestOpenMigrateAndTypedQueries(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.sqlite")
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = orm.Close(db) }()

	runs := 0
	step := orm.Migration{
		Version: "001_sample",
		Apply: func(tx *gorm.DB) error {
			runs++
			return tx.AutoMigrate(&sampleItem{})
		},
	}
	if err := orm.Migrate(db, step); err != nil {
		t.Fatalf("first Migrate: %v", err)
	}
	if err := orm.Migrate(db, step); err != nil {
		t.Fatalf("second Migrate: %v", err)
	}
	if runs != 1 {
		t.Fatalf("migration ran %d times, want 1 (idempotent)", runs)
	}

	row := sampleItem{Key: "alpha", Value: "one"}
	if err := db.Clauses(orm.Upsert([]string{"key"}, []string{"value"})).Create(&row).Error; err != nil {
		t.Fatalf("upsert insert: %v", err)
	}
	row2 := sampleItem{Key: "alpha", Value: "two"}
	if err := db.Clauses(orm.Upsert([]string{"key"}, []string{"value"})).Create(&row2).Error; err != nil {
		t.Fatalf("upsert update: %v", err)
	}
	var got sampleItem
	if err := db.Clauses(orm.Eq("key", "alpha")).First(&got).Error; err != nil {
		t.Fatalf("query: %v", err)
	}
	if got.Value != "two" {
		t.Fatalf("got value %q, want two", got.Value)
	}
}

func TestAutoMigrateOnLegacyUppercaseSQLiteSchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.sqlite")
	db, err := orm.OpenSQLite(dbPath)
	if err != nil {
		t.Fatalf("OpenSQLite: %v", err)
	}
	defer func() { _ = orm.Close(db) }()

	if err := db.Exec(`CREATE TABLE sample_items (id INTEGER PRIMARY KEY AUTOINCREMENT, key TEXT NOT NULL UNIQUE, value TEXT NOT NULL)`).Error; err != nil {
		t.Fatalf("seed legacy schema: %v", err)
	}
	if err := orm.Migrate(db, orm.Migration{
		Version: "001_legacy",
		Apply: func(tx *gorm.DB) error {
			return tx.AutoMigrate(&sampleItem{})
		},
	}); err != nil {
		t.Fatalf("Migrate over legacy uppercase SQLite schema failed: %v", err)
	}
}
