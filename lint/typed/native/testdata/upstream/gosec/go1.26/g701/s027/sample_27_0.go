package main

import (
	"database/sql"
	"net/http"
)

func convertToString(data []byte) string {
	return string(data)
}

func handler(db *sql.DB, r *http.Request) {
	input := r.FormValue("data")
	bytes := []byte(input)
	str := convertToString(bytes)
	db.Query("INSERT INTO logs VALUES ('" + str + "')") //@ diag("G202: SQL string concatenation"), diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
