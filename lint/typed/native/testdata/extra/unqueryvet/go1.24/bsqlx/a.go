package bsqlx

import "github.com/jmoiron/sqlx"

func F(x *sqlx.DB, out any) error {
	return x.Select(out, "SELECT * FROM users")
}
