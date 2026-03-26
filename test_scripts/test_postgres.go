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

	// Test query 1: Simple select
	var count int
	err = db.Select("count(*)").From("_pb_users_auth_").Row(&count)
	if err != nil {
		fmt.Println("✗ Query 1 failed:", err)
	} else {
		fmt.Println("✓ Query 1 success, count:", count)
	}

	// Test query 2: With quoted table name
	err = db.Select("count(*)").From(db.QuoteSimpleColumnName("_pb_users_auth_")).Row(&count)
	if err != nil {
		fmt.Println("✗ Query 2 failed:", err)
	} else {
		fmt.Println("✓ Query 2 success, count:", count)
	}

	// Test query 3: Select with fields
	type Result struct {
		ID string `db:"id"`
	}
	var results []Result
	err = db.Select("id").From("_pb_users_auth_").Limit(1).All(&results)
	if err != nil {
		fmt.Println("✗ Query 3 failed:", err)
	} else {
		fmt.Println("✓ Query 3 success, results:", len(results))
	}

	// Test query 4: Select with table.*
	err = db.Select(db.QuoteSimpleColumnName("_pb_users_auth_") + ".*").From("_pb_users_auth_").Limit(1).All(&results)
	if err != nil {
		fmt.Println("✗ Query 4 failed:", err)
	} else {
		fmt.Println("✓ Query 4 success, results:", len(results))
	}
}
