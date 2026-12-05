package bbun

import "github.com/uptrace/bun"

func F(b *bun.DB) {
	b.NewSelect().ColumnExpr("*")
}
