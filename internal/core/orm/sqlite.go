// Package orm is Millennium Falcon's single persistence foundation over
// gorm.io/gorm and pure-Go modernc.org/sqlite (DA-1, DA-2, DA-3, DA-5, DM-7).
//
// It keeps CGO_ENABLED=0 builds intact while giving every SQLite store:
//   - GORM typed query builders (clause.Eq, clause.OrderBy, clause.OnConflict)
//   - Bound parameters only (no string-concatenated SQL)
//   - Versioned transactional schema migrations (schema_migrations ledger)
//   - Foreign keys enabled, WAL journal mode, and 5s busy timeout
package orm

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
	_ "modernc.org/sqlite"
)

// OpenSQLite opens a pure-Go modernc.org/sqlite database through GORM with
// foreign keys and a 5000ms busy timeout enabled, preserving the database's
// existing journal mode so concurrent WAL readers (e.g., l337 MCP) never fail
// with SQLITE_BUSY on connect.
func OpenSQLite(path string) (*gorm.DB, error) {
	return openSQLiteWithJournal(path, "")
}

// OpenSQLiteSingleFile opens a SQLite database in DELETE journal mode so
// single-file S3/nebula copies capture every committed page without -wal files.
func OpenSQLiteSingleFile(path string) (*gorm.DB, error) {
	return openSQLiteWithJournal(path, "DELETE")
}

func openSQLiteWithJournal(path, journalMode string) (*gorm.DB, error) {
	if path != ":memory:" && !strings.HasPrefix(path, "file:") {
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			return nil, fmt.Errorf("orm: mkdir %s: %w", filepath.Dir(path), err)
		}
	}
	dsn := sqliteDSN(path, journalMode)
	db, err := gorm.Open(sqliteDialector{dsn: dsn}, &gorm.Config{
		Logger:                 logger.Discard,
		SkipDefaultTransaction: true,
	})
	if err != nil {
		return nil, fmt.Errorf("orm: open sqlite %s: %w", path, err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	// Single writer pool prevents SQLITE_BUSY thrashing inside one process.
	sqlDB.SetMaxOpenConns(1)
	return db, nil
}

// Close closes the underlying sql.DB connection pool.
func Close(db *gorm.DB) error {
	if db == nil {
		return nil
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	return sqlDB.Close()
}

func sqliteDSN(path, journalMode string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	dsn := path + sep + "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	if journalMode != "" {
		dsn += "&_pragma=journal_mode(" + journalMode + ")"
	}
	return dsn
}

type sqliteDialector struct {
	dsn string
}

func (d sqliteDialector) Name() string { return "sqlite" }

func (d sqliteDialector) Initialize(db *gorm.DB) error {
	conn, err := sql.Open("sqlite", d.dsn)
	if err != nil {
		return err
	}
	db.ConnPool = conn
	callbacks.RegisterDefaultCallbacks(db, &callbacks.Config{
		LastInsertIDReversed: true,
	})
	for k, v := range clauseBuilders() {
		db.ClauseBuilders[k] = v
	}
	return nil
}

func clauseBuilders() map[string]clause.ClauseBuilder {
	return map[string]clause.ClauseBuilder{
		"INSERT": func(c clause.Clause, builder clause.Builder) {
			if insert, ok := c.Expression.(clause.Insert); ok {
				if stmt, ok := builder.(*gorm.Statement); ok {
					stmt.WriteString("INSERT ")
					if insert.Modifier != "" {
						stmt.WriteString(insert.Modifier)
						stmt.WriteByte(' ')
					}
					stmt.WriteString("INTO ")
					if insert.Table.Name == "" {
						stmt.WriteQuoted(stmt.Table)
					} else {
						stmt.WriteQuoted(insert.Table)
					}
					return
				}
			}
			c.Build(builder)
		},
		"LIMIT": func(c clause.Clause, builder clause.Builder) {
			if limit, ok := c.Expression.(clause.Limit); ok {
				var lmt = -1
				if limit.Limit != nil && *limit.Limit >= 0 {
					lmt = *limit.Limit
				}
				if lmt >= 0 || limit.Offset > 0 {
					builder.WriteString("LIMIT ")
					builder.WriteString(strconv.Itoa(lmt))
				}
				if limit.Offset > 0 {
					builder.WriteString(" OFFSET ")
					builder.WriteString(strconv.Itoa(limit.Offset))
				}
			}
		},
	}
}

func (d sqliteDialector) Migrator(db *gorm.DB) gorm.Migrator {
	return sqliteMigrator{migrator.Migrator{Config: migrator.Config{
		DB:                          db,
		Dialector:                   d,
		CreateIndexAfterCreateTable: true,
	}}}
}

func (d sqliteDialector) DataTypeOf(field *schema.Field) string {
	switch field.DataType {
	case schema.Bool:
		return "numeric"
	case schema.Int, schema.Uint:
		if field.AutoIncrement && !field.PrimaryKey {
			return "integer"
		}
		return "integer"
	case schema.Float:
		return "real"
	case schema.String:
		return "text"
	case schema.Time:
		return "datetime"
	case schema.Bytes:
		return "blob"
	default:
		return string(field.DataType)
	}
}

func (d sqliteDialector) DefaultValueOf(field *schema.Field) clause.Expression {
	if field.AutoIncrement {
		return clause.Expr{SQL: "NULL"}
	}
	return clause.Expr{SQL: "DEFAULT"}
}

func (d sqliteDialector) BindVarTo(writer clause.Writer, _ *gorm.Statement, _ any) {
	writer.WriteByte('?')
}

func (d sqliteDialector) QuoteTo(writer clause.Writer, str string) {
	writer.WriteByte('`')
	if strings.Contains(str, ".") {
		for idx, part := range strings.Split(str, ".") {
			if idx > 0 {
				writer.WriteString(".`")
			}
			writer.WriteString(part)
			writer.WriteByte('`')
		}
		return
	}
	writer.WriteString(str)
	writer.WriteByte('`')
}

func (d sqliteDialector) Explain(sql string, vars ...any) string {
	return logger.ExplainSQL(sql, nil, `"`, vars...)
}

type sqliteMigrator struct {
	migrator.Migrator
}

func (m sqliteMigrator) CurrentDatabase() string { return "main" }

func (m sqliteMigrator) HasTable(value any) bool {
	var count int64
	_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
		return m.DB.Table("sqlite_master").
			Clauses(
				clause.Eq{Column: clause.Column{Name: "type"}, Value: "table"},
				clause.Eq{Column: clause.Column{Name: "name"}, Value: stmt.Table},
			).
			Count(&count).Error
	})
	return count > 0
}

func (m sqliteMigrator) HasColumn(value any, name string) bool {
	var exists bool
	_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
		var rows []struct {
			Name string `gorm:"column:name"`
		}
		// sqlite_master + pragma_table_info table-valued function queried via GORM Table().
		if err := m.DB.Table("pragma_table_info(?)", stmt.Table).
			Clauses(clause.Eq{Column: clause.Column{Name: "name"}, Value: name}).
			Find(&rows).Error; err != nil {
			return err
		}
		exists = len(rows) > 0
		return nil
	})
	return exists
}

func (m sqliteMigrator) HasIndex(value any, name string) bool {
	var count int64
	_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
		idxName := name
		if stmt.Schema != nil {
			if idx := stmt.Schema.LookIndex(name); idx != nil {
				idxName = idx.Name
			}
		}
		return m.DB.Table("sqlite_master").
			Clauses(
				clause.Eq{Column: clause.Column{Name: "type"}, Value: "index"},
				clause.Eq{Column: clause.Column{Name: "tbl_name"}, Value: stmt.Table},
				clause.Eq{Column: clause.Column{Name: "name"}, Value: idxName},
			).
			Count(&count).Error
	})
	return count > 0
}

// HasConstraint reports true for existing SQLite tables because SQLite embeds
// CHECK/FK constraints in CREATE TABLE DDL and does not support ALTER TABLE ADD CONSTRAINT.
func (m sqliteMigrator) HasConstraint(value any, _ string) bool {
	return m.HasTable(value)
}

func (m sqliteMigrator) CreateConstraint(_ any, _ string) error {
	return nil
}

// AlterColumn and MigrateColumn are no-ops because SQLite does not support
// ALTER TABLE ... ALTER COLUMN, and existing legacy tables may use uppercase
// type affinities (TEXT, INTEGER) that match GORM's lowercase types.
func (m sqliteMigrator) AlterColumn(_ any, _ string) error {
	return nil
}

func (m sqliteMigrator) MigrateColumn(_ any, _ *schema.Field, _ gorm.ColumnType) error {
	return nil
}
