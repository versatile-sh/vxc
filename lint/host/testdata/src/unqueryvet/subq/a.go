package subq

import "database/sql"

func F(db *sql.DB) {
	db.Query("SELECT id FROM (SELECT * FROM users) u") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	db.Query("SELECT id FROM users WHERE id IN (SELECT id, name FROM orders)")
}

func G(db *sql.DB) {
	db.Query("x IN (SELECT *)") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
}
