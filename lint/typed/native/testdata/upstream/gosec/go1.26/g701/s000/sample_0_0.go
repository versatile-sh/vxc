package main

import (
	"database/sql"
	"net/http"
)

func handler(db *sql.DB, r *http.Request) {
	name := r.URL.Query().Get("name")
	query := "SELECT * FROM users WHERE name = '" + name + "'" //@ diag("G202: SQL string concatenation")
	db.Query(query)                                            //@ diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
