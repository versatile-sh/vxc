package n1

import "database/sql"

func F(db *sql.DB, ids []int) {
	for _, id := range ids {
		db.Query("SELECT name FROM users WHERE id = ?", id)
	}
}
