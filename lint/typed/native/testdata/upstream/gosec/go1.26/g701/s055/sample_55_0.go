package main

import (
	"database/sql"
	"net/http"
)

type Getter interface {
	Get(string) string
}

func query(db *sql.DB, g Getter) {
	id := g.Get("id")
	db.Query("SELECT * FROM users WHERE id = " + id) //@ diag("G202: SQL string concatenation"), diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}

func handler(db *sql.DB, r *http.Request) {
	query(db, r.URL.Query())
}
