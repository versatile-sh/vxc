// Package interfacebloat is the interfacebloat analyzer of github.com/sashamelentyev/interfacebloat v1.1.0, owned by vxc: it
// reports an interface type with more methods than the max setting, with golangci-lint's interfacebloat settings.
package interfacebloat

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const defaultMax = 10

// Analyzer is interfacebloat with golangci-lint's default settings.
var Analyzer = New(typedapi.InterfacebloatSettings{})

// New returns the analyzer that reports interfaces with more than max methods; nil max keeps the default of 10.
func New(s typedapi.InterfacebloatSettings) *analysis.Analyzer {
	max := defaultMax
	if s.Max != nil {
		max = *s.Max
	}
	return &analysis.Analyzer{
		Name:     "interfacebloat",
		Doc:      "A linter that checks the number of methods inside an interface.",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
			insp.Preorder([]ast.Node{(*ast.InterfaceType)(nil)}, func(node ast.Node) {
				i, ok := node.(*ast.InterfaceType)
				if !ok {
					return
				}
				if n := len(i.Methods.List); n > max {
					pass.Reportf(node.Pos(), "the interface has more than %d methods: %d", max, n)
				}
			})
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.interfacebloat entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.InterfacebloatSettings]("interfacebloat", m)
	if err != nil {
		return nil, fmt.Errorf("interfacebloat settings: %w", err)
	}
	return New(s), nil
}
