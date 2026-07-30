// Package db owns the database connection lifecycle: opening the pool,
// tuning it, and verifying connectivity before the server starts accepting
// traffic.
package db

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq" // blank import — registers the "postgres" driver via its init()
)

// Connect opens a pooled connection to Postgres and pings it once to fail
// fast on startup if the database is unreachable, rather than surfacing a
// confusing error on the first request.
func Connect(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(5 * time.Minute)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}
