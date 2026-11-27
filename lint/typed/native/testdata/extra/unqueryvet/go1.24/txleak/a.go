package txleak

import "database/sql"

func F(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	_, err = tx.Exec("UPDATE t SET a = 1")
	return err
}
