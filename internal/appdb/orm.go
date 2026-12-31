package appdb

import (
	"os"
	"path/filepath"

	"gorm.io/gorm"

	"github.com/ryangerardwilson/millennium-falcon/internal/core/orm"
)

// OpenORM ensures the runtime SQLite file exists (restoring from local mirror
// or Nebula S3 when missing), opens it through internal/core/orm (GORM +
// modernc.org/sqlite), applies versioned transactional migrations, and sets
// mode 0600 (DA-1, DA-5, DM-7).
func OpenORM(name string, steps ...orm.Migration) (*gorm.DB, string, error) {
	return OpenORMWithFreshness(name, nil, steps...)
}

// OpenORMWithFreshness behaves like OpenORM with an optional freshness chooser.
func OpenORMWithFreshness(name string, preferLocal func(localPath, remotePath string) bool, steps ...orm.Migration) (*gorm.DB, string, error) {
	path := File(name)
	if root := os.Getenv("SQLX_ROOT"); root != "" {
		if err := os.MkdirAll(root, 0o700); err != nil {
			return nil, "", err
		}
		if err := os.Chmod(root, 0o700); err != nil {
			return nil, "", err
		}
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, "", err
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return nil, "", err
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := restoreRuntimeFile(path, name, preferLocal); err != nil {
			return nil, "", err
		}
	}
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if err := os.WriteFile(path, nil, 0o600); err != nil {
			return nil, "", err
		}
	}
	db, err := orm.OpenSQLiteSingleFile(path)
	if err != nil {
		return nil, "", err
	}
	if err := orm.Migrate(db, steps...); err != nil {
		_ = orm.Close(db)
		return nil, "", err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = orm.Close(db)
		return nil, "", err
	}
	return db, path, nil
}
