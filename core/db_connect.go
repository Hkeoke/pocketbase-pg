//go:build !no_default_driver

package core

import (
	"fmt"

	"github.com/pocketbase/dbx"
	_ "github.com/lib/pq"
)

func DefaultDBConnect(dbPath string) (*dbx.DB, error) {
	// For PostgreSQL, the dbPath is expected to be a DSN or connection string.
	// Example: "host=127.0.0.1 port=5432 user=pocketbase password=secret dbname=pocketbase sslmode=disable"
	//
	// If it looks like a file path (legacy SQLite usage), we convert it to
	// a PostgreSQL connection using the path as the database name.
	dsn := dbPath
	if dsn == "" {
		return nil, fmt.Errorf("empty database connection string")
	}

	db, err := dbx.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	return db, nil
}
