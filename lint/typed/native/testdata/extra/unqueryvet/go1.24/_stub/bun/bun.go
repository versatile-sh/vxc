// Package bun is a type-checking stub of uptrace/bun for the unqueryvet fixture.
package bun

type DB struct{}

type SelectQuery struct{}

func (db *DB) NewSelect() *SelectQuery { return &SelectQuery{} }

func (q *SelectQuery) ColumnExpr(query string, args ...any) *SelectQuery { return q }
