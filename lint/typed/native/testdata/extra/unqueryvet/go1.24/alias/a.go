package alias

import "database/sql"

func F(db *sql.DB) {
	db.Query("SELECT t.* FROM users t")                                    // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
	db.Query("SELECT u.*, o.* FROM users u JOIN orders o ON o.uid = u.id") // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
}
