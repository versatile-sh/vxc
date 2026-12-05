// Package sqlx is a type-checking stub of jmoiron/sqlx for the unqueryvet fixture.
package sqlx

type DB struct{}

func (db *DB) Select(dest any, query string, args ...any) error { return nil }
