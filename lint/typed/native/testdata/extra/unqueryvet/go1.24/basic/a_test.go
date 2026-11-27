package basic

import "database/sql"

func G(db *sql.DB) { db.Query("SELECT * FROM t") } // want `avoid SELECT \* - explicitly specify needed columns for better performance, maintainability and stability`
