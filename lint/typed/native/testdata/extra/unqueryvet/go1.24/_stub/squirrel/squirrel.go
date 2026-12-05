// Package squirrel is a type-checking stub of Masterminds/squirrel for the unqueryvet fixture.
package squirrel

type SelectBuilder struct{}

func Select(columns ...string) SelectBuilder { return SelectBuilder{} }

func (b SelectBuilder) From(from string) SelectBuilder { return b }
