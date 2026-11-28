package noinlineerr

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer is the upstream analyzer under the name golangci-lint gives it.
var Analyzer = named("noinlineerr", NewAnalyzer())

func named(name string, a *analysis.Analyzer) *analysis.Analyzer {
	if a.Name == name {
		return a
	}
	c := *a
	c.Name = name
	return &c
}
