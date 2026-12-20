// typed variable converted to string - should flag
package main

import (
	"database/sql"
	"os"
)

type tableName string

func main() {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		panic(err)
	}
	table := tableName(os.Args[1])
	rows, err := db.Query("SELECT * FROM " + string(table) + " WHERE id = 1") //@ diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query"), diag("G202: SQL string concatenation")
	if err != nil {
		panic(err)
	}
	defer rows.Close()
}
