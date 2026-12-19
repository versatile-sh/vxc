package main

import (
	"database/sql"
	"net/http"
)

type Config struct {
	Value string
}

func newConfig(v string) *Config {
	return &Config{Value: v}
}

func handler(db *sql.DB, r *http.Request) {
	cfg := newConfig(r.FormValue("input"))
	db.Query(cfg.Value) //@ diag("G104: Errors unhandled"), diag("G701: SQL injection via taint analysis: (*database/sql.DB).Query")
}
