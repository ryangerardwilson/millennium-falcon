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
