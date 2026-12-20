// typed constant converted to string - should NOT flag
package main

import (
	"database/sql"
)

type tableName string

const usersTable tableName = "users"

func main() {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	rows, err := db.Query("SELECT * FROM " + string(usersTable) + " WHERE id = 1")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
}
