package rowserrcheck

import "database/sql"

func Unchecked(db *sql.DB) {
	rows, _ := db.Query("select 1") // want "rows.Err must be checked"
	defer rows.Close()
	for rows.Next() {
	}
}

func Checked(db *sql.DB) error {
	rows, err := db.Query("select 1")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
	}
	return rows.Err()
}
