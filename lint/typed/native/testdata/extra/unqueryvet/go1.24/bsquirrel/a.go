package bsquirrel

import sq "github.com/Masterminds/squirrel"

func F() {
	_ = sq.Select("*").From("users")
	_ = sq.Select().From("users")
}
