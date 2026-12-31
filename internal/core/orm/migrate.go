package orm

import (
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// SchemaMigration records each applied schema version in the database (DM-7, DA-5).
type SchemaMigration struct {
	Version   string `gorm:"primaryKey"`
	AppliedAt int64  `gorm:"not null"`
}

func (SchemaMigration) TableName() string { return "schema_migrations" }

// Migration is one numbered, idempotent schema step.
type Migration struct {
	Version string
	Apply   func(tx *gorm.DB) error
}

// Migrate applies all unapplied migrations in order, each inside a transaction
// recorded in schema_migrations (DM-7, DA-5).
func Migrate(db *gorm.DB, steps ...Migration) error {
	if err := db.AutoMigrate(&SchemaMigration{}); err != nil {
		return fmt.Errorf("orm: ensure schema_migrations: %w", err)
	}
	for _, step := range steps {
		if err := applyMigration(db, step); err != nil {
			return fmt.Errorf("orm: migration %s: %w", step.Version, err)
		}
	}
	return nil
}

func applyMigration(db *gorm.DB, step Migration) error {
	return db.Transaction(func(tx *gorm.DB) error {
		var existing SchemaMigration
		err := tx.Clauses(Eq("version", step.Version)).First(&existing).Error
		if err == nil {
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := step.Apply(tx); err != nil {
			return err
		}
		rec := SchemaMigration{
			Version:   step.Version,
			AppliedAt: time.Now().UTC().Unix(),
		}
		return tx.Create(&rec).Error
	})
}
