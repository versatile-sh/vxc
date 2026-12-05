// Package gorm is a type-checking stub of gorm.io/gorm for the unqueryvet fixture.
package gorm

type DB struct{}

func (db *DB) Select(query any, args ...any) *DB { return db }

func (db *DB) Find(dest any, conds ...any) *DB { return db }
