package main

import (
	"fmt"
	"log"
	"os"

	"github.com/pocketbase/pocketbase"
)

func main() {
	app := pocketbase.New()

	// Bootstrap the app
	if err := app.Bootstrap(); err != nil {
		log.Fatal(err)
	}
	defer app.ResetBootstrapState()

	fmt.Println("✓ App bootstrapped")

	// Test 1: Find by name
	col1, err1 := app.FindCachedCollectionByNameOrId("users")
	if err1 != nil {
		fmt.Println("✗ Find by name 'users' failed:", err1)
	} else {
		fmt.Printf("✓ Find by name 'users' success: ID=%s, Name=%s\n", col1.Id, col1.Name)
	}

	// Test 2: Find by ID
	col2, err2 := app.FindCachedCollectionByNameOrId("_pb_users_auth_")
	if err2 != nil {
		fmt.Println("✗ Find by ID '_pb_users_auth_' failed:", err2)
	} else {
		fmt.Printf("✓ Find by ID '_pb_users_auth_' success: ID=%s, Name=%s\n", col2.Id, col2.Name)
	}

	// Test 3: Try to query records using the collection
	if col2 != nil {
		records, err := app.FindRecordsByFilter(col2.Name, "", "", 1, 0)
		if err != nil {
			fmt.Println("✗ Query records failed:", err)
		} else {
			fmt.Printf("✓ Query records success: found %d records\n", len(records))
		}
	}

	os.Exit(0)
}
