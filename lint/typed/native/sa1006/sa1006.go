// Package sa1006 is staticcheck's SA1006: a printf-style call whose only argument is a dynamic format string.
package sa1006

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports fmt.Printf(s), fmt.Fprintf(w, s) and their kin when s is a variable or a call, with the fix that
// calls the print-style function.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1006",
	Doc:      "Printf with dynamic first argument and no further arguments",
	URL:      "https://staticcheck.dev/docs/checks/#SA1006",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var callees = check.NewSymbols(
	"fmt.Errorf", "fmt.Printf", "fmt.Sprintf", "log.Fatalf", "log.Panicf", "log.Printf", "(*log.Logger).Printf",
	"(*testing.common).Logf", "(*testing.common).Errorf", "(*testing.common).Fatalf", "(*testing.common).Skipf",
	"(testing.TB).Logf", "(testing.TB).Errorf", "(testing.TB).Fatalf", "(testing.TB).Skipf", "fmt.Fprintf",
)

func arguments(name string) int {
	if name == "fmt.Fprintf" {
		return 2
	}
	return 1
}

func run(pass *analysis.Pass) (any, error) {
	visible := map[string]bool{}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if check.Rejects(len(call.Args) != 1 && len(call.Args) != 2) {
			return
		}
		name := callees.Of(pass.TypesInfo, call.Fun)
		if name == "" || len(call.Args) != arguments(name) {
			return
		}
		path := check.Func(pass.TypesInfo, call.Fun).Pkg().Path()
		seen, ok := visible[path]
		if !ok {
			seen = path != pass.Pkg.Path() && check.Visible(pass, path)
			visible[path] = seen
		}
		if !seen {
			return
		}
		arg := ast.Unparen(call.Args[len(call.Args)-1])
		switch arg.(type) {
		case *ast.CallExpr, *ast.Ident:
		default:
			return
		}
		if _, ok := pass.TypesInfo.TypeOf(arg).(*types.Tuple); ok {
			return
		}
		alt := "errors.New"
		if name != "fmt.Errorf" {
			alt = check.Render(pass.Fset, call.Fun)
			alt = alt[:len(alt)-1]
		}
		pass.Report(analysis.Diagnostic{
			Pos: call.Pos(), End: call.End(),
			Message: "printf-style function with dynamic format string and no further arguments should use print-style function instead",
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   fmt.Sprintf("Use %s instead of %s", alt, name),
				TextEdits: []analysis.TextEdit{{Pos: call.Fun.Pos(), End: call.Fun.End(), NewText: []byte(alt)}},
			}},
		})
	})
	return nil, nil
}
