package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
	_ "modernc.org/sqlite"
)

// Open returns a *sql.DB for PostgreSQL (DATABASE_URL) or SQLite (when url empty or sqlite:).
func Open(ctx context.Context, databaseURL string) (*sql.DB, bool, error) {
	databaseURL = strings.TrimSpace(databaseURL)
	if databaseURL == "" {
		path := strings.TrimSpace(os.Getenv("SQLITE_PATH"))
		if path == "" {
			path = "calorie.db"
		}
		dsn := fmt.Sprintf("file:%s?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)", path)
		db, err := sql.Open("sqlite", dsn)
		if err != nil {
			return nil, false, fmt.Errorf("sqlite open: %w", err)
		}
		db.SetMaxOpenConns(1)
		if err := db.PingContext(ctx); err != nil {
			_ = db.Close()
			return nil, false, fmt.Errorf("sqlite ping: %w", err)
		}
		return db, false, nil
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, true, fmt.Errorf("postgres open: %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, true, fmt.Errorf("postgres ping: %w", err)
	}
	return db, true, nil
}

func Migrate(ctx context.Context, db *sql.DB, postgres bool) error {
	if postgres {
		if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS entries (
	id BIGSERIAL PRIMARY KEY,
	name TEXT NOT NULL,
	calories INTEGER NOT NULL CHECK (calories >= 0),
	eaten_on DATE NOT NULL,
	created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
)`); err != nil {
			return err
		}
		_, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_entries_eaten_on ON entries(eaten_on)`)
		return err
	}
	if _, err := db.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS entries (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	calories INTEGER NOT NULL CHECK (calories >= 0),
	eaten_on TEXT NOT NULL,
	created_at TEXT NOT NULL DEFAULT (datetime('now'))
)`); err != nil {
		return err
	}
	_, err := db.ExecContext(ctx, `CREATE INDEX IF NOT EXISTS idx_entries_eaten_on ON entries(eaten_on)`)
	return err
}
