// Package st1023 is staticcheck's ST1023: a local variable declaration whose type the right-hand side already gives,
// QF1011's checker with the settings that leave out helpful types.
package st1023

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"

	"github.com/versatile-sh/vxc/lint/typed/native/qf1011"
)

// Analyzer reports what QF1011 reports, with "should", except in packages that import syscall or unsafe, for blank
// names, for named constants that are not predeclared and for untyped values other than literals.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1023",
	Doc:      "Redundant type in variable declaration",
	URL:      "https://staticcheck.dev/docs/checks/#ST1023",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) { return qf1011.Redundant(pass, "should", false) }
