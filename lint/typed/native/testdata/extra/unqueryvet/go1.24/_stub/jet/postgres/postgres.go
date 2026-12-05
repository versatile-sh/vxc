// Package postgres is a type-checking stub of go-jet/jet/v2/postgres for the unqueryvet fixture.
package postgres

type Projection interface{}

type SelectStatement struct{}

func (s SelectStatement) FROM(table any) SelectStatement { return s }

var STAR Projection

func SELECT(projections ...Projection) SelectStatement { return SelectStatement{} }
