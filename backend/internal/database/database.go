// Package database opens the SQLite database every module stores its data in
package database

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"
	"uuid"

	"github.com/pressly/goose/v3"
	sqlite "modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"

	"github.com/natrontech/spesr/backend/resources"
)

// Open opens the SQLite database file at path and brings its schema up to date
func Open(ctx context.Context, path string) (*sql.DB, error) {
	// WAL and a busy timeout let readers and the writer coexist, and immediate transactions avoid upgrade deadlocks
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(10000)&_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=synchronous(NORMAL)&_txlock=immediate")
	if err != nil {
		return nil, fmt.Errorf("failed to open the database: %w", err)
	}

	err = migrate(ctx, db)
	if err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}

func migrate(ctx context.Context, db *sql.DB) error {
	// Sub only fails for an invalid path, and this one is a constant
	fsys, _ := fs.Sub(resources.Migrations, "migrations")
	provider, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	if err != nil {
		return fmt.Errorf("failed to create migration provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("failed to apply migrations: %w", err)
	}
	for _, r := range results {
		slog.InfoContext(ctx, "Applied database migration", slog.String("migration", r.Source.Path), slog.Duration("duration", r.Duration))
	}
	return nil
}

// Now returns the current time as unix milliseconds, the timestamp format of every table
func Now() int64 {
	return time.Now().UnixMilli()
}

// NewID returns a new sortable UUIDv7 string
func NewID() string {
	return uuid.NewV7().String()
}

// IsUniqueViolation reports whether err is a unique constraint violation
func IsUniqueViolation(err error) bool {
	return hasCode(err, sqlite3.SQLITE_CONSTRAINT_UNIQUE)
}

// IsForeignKeyViolation reports whether err means a row refers to one that doesn't exist
func IsForeignKeyViolation(err error) bool {
	return hasCode(err, sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY)
}

func hasCode(err error, code int) bool {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	return ok && sqliteErr.Code() == code
}
