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
	fmt.Println("\nListing all collections:")

	type Collection struct {
		ID   string `db:"id"`
		Name string `db:"name"`
		Type string `db:"type"`
	}
	
	var collections []Collection
	err = db.Select("id", "name", "type").
		From("_collections").
		OrderBy("name").
		All(&collections)
	
	if err != nil {
		log.Fatal("Failed to list collections:", err)
	}

	if len(collections) == 0 {
		fmt.Println("  (no collections found)")
	} else {
		for i, col := range collections {
			fmt.Printf("  %d. ID: %s, Name: %s, Type: %s\n", i+1, col.ID, col.Name, col.Type)
		}
	}

	fmt.Println("\nTotal collections:", len(collections))
	
	// Check if users table exists
	fmt.Println("\nChecking users table:")
	var count int
	err = db.Select("count(*)").From("users").Row(&count)
	if err != nil {
		fmt.Println("  ✗ Error:", err)
	} else {
		fmt.Printf("  ✓ Users table exists with %d records\n", count)
	}
}
