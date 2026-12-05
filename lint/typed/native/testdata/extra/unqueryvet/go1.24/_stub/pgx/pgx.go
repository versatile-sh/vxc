// Package pgx is a type-checking stub of jackc/pgx/v5 for the unqueryvet fixture.
package pgx

import "context"

type Conn struct{}

type Rows interface{}

func (c *Conn) Query(ctx context.Context, sql string, args ...any) (Rows, error) { return nil, nil }
