package repository

import (
	"database/sql"
	"log"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

// database is the shared connection pool returned by GetDbInstance.
var database *sql.DB

// dbOnce makes sure GetDbInstance opens the database only once.
var dbOnce sync.Once

// GetDbInstance returns the shared database (./Neetko.db), opening it on the
// first call. It is safe to call from several goroutines. Foreign keys are
// turned on. If the database cannot be opened, it calls log.Fatal, which
// stops the program.
func GetDbInstance() *sql.DB {
	dbOnce.Do(func() {
		if database == nil {
			if database == nil {
				db, err := sql.Open("sqlite3", "./Neetko.db?_foreign_keys=on&_journal_mode=WAL")
				if err != nil {
					log.Fatal(err)
				}
				database = db
			}
		}
	})
	return database
}
