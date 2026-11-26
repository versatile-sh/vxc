package sqli

import (
	"database/sql"
	"fmt"
)

func F(db *sql.DB, id string) {
	db.Query("SELECT name FROM users WHERE id = '" + id + "'")
	q := fmt.Sprintf("DELETE FROM users WHERE id = '%s'", id)
	db.Exec(q)
}
