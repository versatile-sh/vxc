package main

import (
	"database/sql"
	"net/http"
	"strings"
)

func handler(db *sql.DB, r *http.Request) {
	userInput := r.FormValue("search")
	sanitized := attemptSanitize(userInput)
	query := "SELECT * FROM users WHERE name = '" + sanitized + "'" //@ diag("G202: SQL string concatenation")
	db.Query(query)                                                 //@ diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}

func attemptSanitize(input string) string {
	// Ineffective sanitization - still tainted
	return strings.TrimSpace(input)
}
