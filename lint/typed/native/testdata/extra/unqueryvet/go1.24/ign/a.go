package ign

import "database/sql"

type dbg struct{}

func (dbg) Query(q string) {}

func F(db *sql.DB, d dbg) {
	db.Query("SELECT * FROM users") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	d.Query("SELECT * FROM users")  // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
}
