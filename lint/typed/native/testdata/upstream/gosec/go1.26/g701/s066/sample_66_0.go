package main

import (
	"database/sql"
	"net/http"
)

func handler(db *sql.DB, r *http.Request) {
	userInput := r.FormValue("data")
	var iface interface{} = userInput
	str, _ := iface.(string)
	query := "SELECT * FROM users WHERE data = '" + str + "'" //@ diag("G202: SQL string concatenation")
	db.Query(query)                                           //@ diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
