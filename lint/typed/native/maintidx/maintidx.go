// Package maintidx is the maintidx linter of github.com/yagipy/maintidx v1.0.0, owned by vxc: a function whose
// maintainability index is below under, with golangci-lint's maintidx settings.
package maintidx

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const defaultUnder = 20

// Analyzer reports what the hosted maintidx reports with its default settings.
var Analyzer = New(typedapi.MaintidxSettings{})

// Configure builds the analyzer from a linters.settings.maintidx entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.MaintidxSettings]("maintidx", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

// New builds the analyzer that reports the functions under the threshold of the settings, 20 when unset.
func New(s typedapi.MaintidxSettings) *analysis.Analyzer {
	under := defaultUnder
	if s.Under != nil {
		under = *s.Under
	}
	return &analysis.Analyzer{
		Name: "maintidx",
		Doc:  "maintidx measures the maintainability index of each function.",
		Run: func(pass *analysis.Pass) (any, error) {
			return run(pass, under)
		},
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

func run(pass *analysis.Pass, under int) (any, error) {
	i := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.FuncDecl)(nil),
	}

	i.Preorder(nodeFilter, func(n ast.Node) {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return
		}
		v := analyze(fn)
		v.calc(loc(pass.Fset, fn))
		if v.maintIdx < under {
			pass.Reportf(fn.Pos(), "Function name: %v, Cyclomatic Complexity: %v, Halstead Volume: %0.2f, Maintainability Index: %v", fn.Name, v.cyc, v.halstVol, v.maintIdx)
		}
	})

	return nil, nil
}

func analyze(n ast.Node) *visitor {
	v := newVisitor()
	ast.Walk(v, n)
	v.halstVol = v.value()
	return v
}

func loc(fs *token.FileSet, n *ast.FuncDecl) int {
	f := fs.File(n.Pos())
	return f.Line(n.End()) - f.Line(n.Pos()) + 1
}
