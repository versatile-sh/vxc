// Package sa4001 is staticcheck's SA4001: &*x and *&x, which copy nothing.
package sa4001

import (
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports &*x, unless x is an identifier cgo generated, and *&x.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4001",
	Doc:      "&*x gets simplified to x, it does not copy x",
	URL:      "https://staticcheck.dev/docs/checks/#SA4001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func cgo(name string) bool {
	for _, prefix := range []string{"_Cfunc_", "_Cvar_"} {
		if rest, ok := strings.CutPrefix(name, prefix); ok && rest != "" {
			return true
		}
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.UnaryExpr)(nil), (*ast.StarExpr)(nil)}, func(n ast.Node) {
		switch e := n.(type) {
		case *ast.UnaryExpr:
			if e.Op != token.AND {
				return
			}
			star, ok := ast.Unparen(e.X).(*ast.StarExpr)
			if !ok {
				return
			}
			if id, ok := ast.Unparen(star.X).(*ast.Ident); !ok || !cgo(id.Name) {
				pass.Report(analysis.Diagnostic{Pos: e.Pos(), End: e.End(), Message: "&*x will be simplified to x. It will not copy x."})
			}
		case *ast.StarExpr:
			if addr, ok := ast.Unparen(e.X).(*ast.UnaryExpr); ok && addr.Op == token.AND {
				pass.Report(analysis.Diagnostic{Pos: e.Pos(), End: e.End(), Message: "*&x will be simplified to x. It will not copy x."})
			}
		}
	})
	return nil, nil
}
