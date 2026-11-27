package basic

import "database/sql"

const q1 = "SELECT * FROM users" // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`

var q2 = `select * from orders` // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`

func F(db *sql.DB) {
	db.Query("SELECT * FROM users") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	db.QueryRow("SELECT COUNT(*) FROM users")
	db.Query("SELECT * FROM information_schema.tables")
	db.Query("SELECT * FROM temp_x") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	db.Query("SELECT id FROM users")
	q := "SELECT * FROM accounts" // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	_ = q
}
