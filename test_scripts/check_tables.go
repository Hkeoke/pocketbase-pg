package main

import (
	"fmt"
	"log"

	"github.com/pocketbase/dbx"
	_ "github.com/lib/pq"
)

func main() {
	// Connect to PostgreSQL
	dsn := "postgres://postgres:marble@127.0.0.1:5432/pocketbase?sslmode=disable"
	
	db, err := dbx.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Failed to connect:", err)
	}
	defer db.Close()

	fmt.Println("✓ Connected to PostgreSQL")
	fmt.Println("\nListing all tables:")

	// Query to list all tables in the public schema
	type Table struct {
		TableName string `db:"tablename"`
	}
	
	var tables []Table
	err = db.NewQuery(`
		SELECT tablename 
		FROM pg_catalog.pg_tables 
		WHERE schemaname = 'public'
		ORDER BY tablename
	`).All(&tables)
	
	if err != nil {
		log.Fatal("Failed to list tables:", err)
	}

	if len(tables) == 0 {
		fmt.Println("  (no tables found)")
	} else {
		for i, table := range tables {
			fmt.Printf("  %d. %s\n", i+1, table.TableName)
		}
	}

	fmt.Println("\nTotal tables:", len(tables))
}
