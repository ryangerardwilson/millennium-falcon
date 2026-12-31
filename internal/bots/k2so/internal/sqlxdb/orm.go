package sqlxdb

import (
	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

// OpenORM ensures the harness SQLite database is restored and migrated, then
// opens it through internal/core/orm (GORM + pure-Go modernc.org/sqlite) (DA-1..DA-3).
func OpenORM() (*gorm.DB, error) {
	path, err := open()
	if err != nil {
		return nil, err
	}
	return orm.OpenSQLite(path)
}
