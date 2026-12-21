package repository

import (
	"database/sql"
	"fmt"

	_ "github.com/mattn/go-sqlite3"
)

// Open opens the SQLite database at path, creating the file if needed, with
// foreign keys enforced (so ON DELETE CASCADE works) and WAL journaling.
// It does not connect yet; call PingContext to check the database is usable.
func Open(path string) (*sql.DB, error) {
	return sql.Open("sqlite3", fmt.Sprintf("%s?_foreign_keys=on&_journal_mode=WAL", path))
}
