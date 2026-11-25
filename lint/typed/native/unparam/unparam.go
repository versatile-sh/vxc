// Package unparam is the unparam linter of mvdan.cc/unparam, owned by vxc: unused function parameters and results,
// with golangci-lint's unparam settings.
package unparam

import (
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer reports what the hosted unparam reports with golangci-lint's default settings.
var Analyzer = New(typedapi.UnparamSettings{})

// New returns the analyzer for the given settings.
func New(s typedapi.UnparamSettings) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:       "unparam",
		Doc:        "reports unused function parameters and results, with golangci-lint's unparam settings",
		Requires:   []*analysis.Analyzer{buildssa.Analyzer},
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			c := &checker{
				exported: s.CheckExported,
				pkg:      pkg{syntax: pass.Files, types: pass.Pkg, info: pass.TypesInfo},
				prog:     pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA).Pkg.Prog,
			}
			for _, i := range c.check() {
				pass.Report(analysis.Diagnostic{Pos: i.pos, Message: i.fname + " - " + i.msg})
			}
			return struct{}{}, nil
		},
	}
}

// Configure builds the analyzer from a linters.settings.unparam entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.UnparamSettings]("unparam", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}
