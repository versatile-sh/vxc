package sqlclosecheck

import "database/sql"

func NotClosed(db *sql.DB) {
	rows, _ := db.Query("select 1") // want "Rows/Stmt/NamedStmt was not closed"
	_ = rows.Err()
}

func NoDefer(db *sql.DB) {
	rows, _ := db.Query("select 1")
	_ = rows.Err()
	rows.Close() // want "Close should use defer"
}

func Deferred(db *sql.DB) {
	rows, _ := db.Query("select 1")
	defer rows.Close()
	_ = rows.Err()
}
