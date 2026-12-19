package main

import (
	"database/sql"
	"net/http"
)

func parseInput(input string) (string, error) {
	return input, nil
}

func handler(db *sql.DB, r *http.Request) {
	data := r.FormValue("data")
	parsed, _ := parseInput(data)
	db.Query("SELECT * FROM data WHERE value = '" + parsed + "'") //@ diag("G202: SQL string concatenation"), diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
