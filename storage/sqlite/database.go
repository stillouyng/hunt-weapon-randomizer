package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "modernc.org/sqlite"
)

func OpenDatabase(ctx context.Context, path string) (*sql.DB, error) {
	if err := os.MkdirAll("data", 0755); err != nil {
		return nil, fmt.Errorf("sqlite: could not create database directory: %w", err)
	}

	db, openErr := sql.Open("sqlite", path)
	if openErr != nil {
		return nil, fmt.Errorf("sqlite: could not open database: %w", openErr)
	}

	db.SetMaxOpenConns(2)

	if pingErr := db.PingContext(ctx); pingErr != nil {
		closeErr := db.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("sqlite: could not close database: %w", closeErr)
		}
		return nil, fmt.Errorf("sqlite: could not ping database: %w", pingErr)
	}

	if _, execErr := db.ExecContext(ctx, "PRAGMA foreign_keys = ON"); execErr != nil {
		closeErr := db.Close()
		if closeErr != nil {
			return nil, fmt.Errorf("sqlite: could not close database: %w", closeErr)
		}
		return nil, fmt.Errorf("sqlite: could not enable WAL: %w", execErr)
	}

	return db, nil
}
