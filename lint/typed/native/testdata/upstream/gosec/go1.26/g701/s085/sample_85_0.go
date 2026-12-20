package main

import (
	"database/sql"
	"net/http"
)

func handler(db *sql.DB, r *http.Request) {
	var query string

	if r.Method == "GET" {
		query = r.URL.Query().Get("q")
		goto execute
	}

	query = r.FormValue("q")

execute:
	sql := "SELECT * FROM users WHERE search = '" + query + "'" //@ diag("G202: SQL string concatenation")
	db.Query(sql)                                               //@ diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
