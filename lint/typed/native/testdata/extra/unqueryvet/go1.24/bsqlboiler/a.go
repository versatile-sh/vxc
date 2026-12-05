package bsqlboiler

import "github.com/volatiletech/sqlboiler/v4/queries/qm"

func F() qm.QueryMod {
	return qm.Select("*")
}
