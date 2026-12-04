// Package nilnesserr is the nilnesserr linter of github.com/alingse/nilnesserr, owned by vxc: a function that checks
// err != nil and then returns a different nil error value.
package nilnesserr

import (
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
)

const (
	linterDoc = `Reports constructs that checks for err != nil, but returns a different nil value error.
Powered by nilness and nilerr.`

	linterReturnMessage       = "return a nil value error after check error"
	linterCallMessage         = "call function with a nil value error after check error"
	linterVariadicCallMessage = "call variadic function with a nil value error after check error"
)

// Analyzer reports what the hosted nilnesserr reports, with its default settings.
var Analyzer = &analysis.Analyzer{
	Name: "nilnesserr",
	Doc:  linterDoc,
	Run: func(pass *analysis.Pass) (any, error) {
		_, _ = runNilnesserr(pass)
		return nil, nil
	},
	Requires: []*analysis.Analyzer{buildssa.Analyzer},
}
