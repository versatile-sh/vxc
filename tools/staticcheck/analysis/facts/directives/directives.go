package directives

import (
	"reflect"

	"golang.org/x/tools/go/analysis"
	"github.com/versatile-sh/vxc/tools/staticcheck/analysis/lint"
)

func directives(pass *analysis.Pass) (any, error) {
	return lint.ParseDirectives(pass.Files, pass.Fset), nil
}

var Analyzer = &analysis.Analyzer{
	Name:             "directives",
	Doc:              "extracts linter directives",
	Run:              directives,
	RunDespiteErrors: true,
	ResultType:       reflect.TypeFor[[]lint.Directive](),
}
