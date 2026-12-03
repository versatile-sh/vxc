// Package sa4029 is staticcheck's SA4029: x = sort.IntSlice(x), which converts and does not sort.
package sa4029

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a slice assigned its own conversion to sort.Float64Slice, sort.IntSlice or sort.StringSlice, with
// the fix that calls the sorting function.
var Analyzer = rule.Typed{
	Name:     "SA4029",
	Doc:      "Ineffective attempt at sorting slice",
	URL:      "https://staticcheck.dev/docs/checks/#SA4029",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func alternative(name string) string {
	switch name {
	case "sort.Float64Slice":
		return "Float64s"
	case "sort.IntSlice":
		return "Ints"
	case "sort.StringSlice":
		return "Strings"
	}
	return ""
}

func wanted(name string) bool { return alternative(name) != "" }

func run(pass *rule.Pass) error {
	if pass.Pkg.Path() == "sort" || !check.Visible(pass.Analysis(), "sort") {
		return nil
	}
	info := pass.TypesInfo
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.AssignStmt)(nil)}, func(n ast.Node) {
		assign := n.(*ast.AssignStmt)
		if assign.Tok != token.ASSIGN {
			return
		}
		lhs, ok := check.One(assign.Lhs)
		if !ok {
			return
		}
		target, ok := lhs.(*ast.Ident)
		if !ok {
			return
		}
		rhs, ok := check.One(assign.Rhs)
		if !ok {
			return
		}
		call, ok := rhs.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || !check.Same(target, call.Args[0]) {
			return
		}
		name, obj := check.Symbol(info, call.Fun, wanted)
		if !wanted(name) {
			return
		}
		if _, ok := types.Unalias(info.TypeOf(target)).(*types.Slice); !ok {
			return
		}
		typeName := types.TypeString(types.Unalias(obj.(*types.TypeName).Type()), nil)
		alt := alternative(typeName)
		fix := &ast.CallExpr{Fun: &ast.SelectorExpr{X: &ast.Ident{Name: "sort"}, Sel: &ast.Ident{Name: alt}}, Args: []ast.Expr{target}}
		pass.Report(rule.Diagnostic{
			Pos: assign.Pos(), End: assign.End(),
			Message: fmt.Sprintf("%s is a type, not a function, and %s doesn't sort your values; consider using sort.%s instead", typeName, check.Render(pass.Fset, assign.Rhs[0]), alt),
			SuggestedFixes: []rule.SuggestedFix{{
				Message:   fmt.Sprintf("Replace with call to sort.%s", alt),
				TextEdits: []rule.TextEdit{{Pos: assign.Pos(), End: assign.End(), NewText: []byte(check.Render(pass.Fset, fix))}},
			}},
		})
	})
	return nil
}
