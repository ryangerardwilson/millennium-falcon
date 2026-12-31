// Package peer keeps managed tmux sessions: the record of which tmux sessions
// are managed, the row layout rule that makes "abc 3" an address, and the peer
// id stamped on each pane. k2so owns peers; ship core owns layout.
package peer

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/appdb"
	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

const databaseName = "tesseract-peers"

type managedSessionRow struct {
	ID        string `gorm:"column:id;primaryKey;check:managed_session_nonempty,id <> '' AND name <> ''"`
	Name      string `gorm:"column:name;not null;uniqueIndex:managed_session_name"`
	Kind      string `gorm:"column:kind;not null;check:managed_session_kind,kind IN ('work', 'super')"`
	CreatedAt int64  `gorm:"column:created_at;not null"`
}

func (managedSessionRow) TableName() string { return "managed_session" }

// Managed is one managed session record.
type Managed struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Kind      string `json:"kind"`
	CreatedAt int64  `json:"created_at"`
}

func openDB() (*gorm.DB, string, error) {
	return appdb.OpenORM(databaseName,
		orm.Migration{
			Version: "001_managed_session",
			Apply: func(tx *gorm.DB) error {
				if err := tx.AutoMigrate(&managedSessionRow{}); err != nil {
					return err
				}
				return migrateOperatorKindTx(tx)
			},
		},
	)
}

func migrateOperatorKindTx(tx *gorm.DB) error {
	var row struct {
		SQL string `gorm:"column:sql"`
	}
	err := tx.Table("sqlite_master").
		Select("sql").
		Clauses(orm.Eq("type", "table"), orm.Eq("name", "managed_session")).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil || !strings.Contains(row.SQL, "'root'") {
		return err
	}
	var existing []managedSessionRow
	if err := tx.Limit(1000).Find(&existing).Error; err != nil {
		return err
	}
	if err := tx.Migrator().DropTable(&managedSessionRow{}); err != nil {
		return err
	}
	if err := tx.AutoMigrate(&managedSessionRow{}); err != nil {
		return err
	}
	for _, r := range existing {
		if r.Name == "root" {
			r.Name = "super"
		}
		if r.Kind == "root" {
			r.Kind = "super"
		}
		if err := tx.Create(&r).Error; err != nil {
			return err
		}
	}
	return nil
}

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func rowToManaged(r managedSessionRow) Managed {
	return Managed{ID: r.ID, Name: r.Name, Kind: r.Kind, CreatedAt: r.CreatedAt}
}

func record(name, kind string) (Managed, error) {
	if m, ok, err := lookup(name); err != nil || ok && m.Kind == kind {
		return m, err
	}
	db, path, err := openDB()
	if err != nil {
		return Managed{}, err
	}
	defer func() { _ = orm.Close(db) }()

	row := managedSessionRow{
		ID:        newID(),
		Name:      name,
		Kind:      kind,
		CreatedAt: time.Now().UTC().Unix(),
	}
	if err := db.Clauses(orm.Upsert([]string{"name"}, []string{"kind"})).Create(&row).Error; err != nil {
		return Managed{}, err
	}
	_ = appdb.PublishObject(path, databaseName)
	var saved managedSessionRow
	if err := db.Clauses(orm.Eq("name", name)).First(&saved).Error; err != nil {
		return Managed{}, fmt.Errorf("managed session %s was not recorded: %w", name, err)
	}
	return rowToManaged(saved), nil
}

// lookup queries managed_session directly by name (DA-8).
func lookup(name string) (Managed, bool, error) {
	db, _, err := openDB()
	if err != nil {
		return Managed{}, false, err
	}
	defer func() { _ = orm.Close(db) }()
	var row managedSessionRow
	err = db.Clauses(orm.Eq("name", name)).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Managed{}, false, nil
	}
	if err != nil {
		return Managed{}, false, err
	}
	return rowToManaged(row), true, nil
}

func list() ([]Managed, error) {
	db, _, err := openDB()
	if err != nil {
		return nil, err
	}
	defer func() { _ = orm.Close(db) }()
	var rows []managedSessionRow
	if err := db.Clauses(orm.OrderAsc("name")).Limit(1000).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Managed, 0, len(rows))
	for _, r := range rows {
		out = append(out, rowToManaged(r))
	}
	return out, nil
}

func forget(name string) error {
	db, path, err := openDB()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Clauses(orm.Eq("kind", "work"), orm.Eq("name", name)).Delete(&managedSessionRow{}).Error; err != nil {
		return err
	}
	_ = appdb.PublishObject(path, databaseName)
	return nil
}

func rename(from, to string) error {
	db, path, err := openDB()
	if err != nil {
		return err
	}
	defer func() { _ = orm.Close(db) }()
	if err := db.Model(&managedSessionRow{}).
		Clauses(orm.Eq("name", from)).
		Update("name", to).Error; err != nil {
		return err
	}
	_ = appdb.PublishObject(path, databaseName)
	return nil
}
