// Package sa9008 is staticcheck's SA9008 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: the else branch of an if
// with a comma-ok type assertion that reads the variable the assertion shadowed.
package sa9008

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/astutil"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a read, in the else branch of "if v, ok := v.(T); ok", of the v the assertion declared, with the
// declaration and the shadowed variable as related information.
var Analyzer = &analysis.Analyzer{
	Name:     "SA9008",
	Doc:      "else branch of a type assertion is probably not reading the right value",
	URL:      "https://staticcheck.dev/docs/checks/#SA9008",
	Requires: []*analysis.Analyzer{inspect.Analyzer, buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	irpkg := pass.ResultOf[buildir.Analyzer].(*buildir.IR).Pkg
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		obj, assert, ok := shadowing(stmt)
		if !ok {
			return
		}
		shadow := pass.TypesInfo.ObjectOf(obj)
		if shadow == nil {
			return
		}
		shadowed := assert.X

		path, exact := astutil.PathEnclosingInterval(check.File(pass, shadow.Pos()), shadow.Pos(), shadow.Pos())
		if !exact {
			return
		}
		irfn := ir.EnclosingFunction(irpkg, path)
		if irfn == nil {
			return
		}

		shadoweeIR, isAddr := irfn.ValueForExpr(obj)
		if shadoweeIR == nil || isAddr {
			return
		}

		if stmt.Else == nil {
			return
		}

		ast.Inspect(stmt.Else, func(node ast.Node) bool {
			ident, ok := node.(*ast.Ident)
			if !ok {
				return true
			}
			if pass.TypesInfo.ObjectOf(ident) != shadow {
				return true
			}

			v, isAddr := irfn.ValueForExpr(ident)
			if v == nil || isAddr {
				return true
			}
			if irutil.Flatten(v) != shadoweeIR {
				return true
			}

			pass.Report(analysis.Diagnostic{
				Pos:     ident.Pos(),
				End:     ident.End(),
				Message: fmt.Sprintf("%s refers to the result of a failed type assertion and is a zero value, not the value that was being type-asserted", check.Render(pass.Fset, ident)),
				Related: []analysis.RelatedInformation{
					{Pos: shadow.Pos(), End: token.NoPos, Message: "this is the variable being read"},
					{Pos: shadowed.Pos(), End: shadowed.End(), Message: "this is the variable being shadowed"},
				},
			})
			return true
		})
	})
	return nil, nil
}

func shadowing(stmt *ast.IfStmt) (*ast.Ident, *ast.TypeAssertExpr, bool) {
	init, isAssign := stmt.Init.(*ast.AssignStmt)
	if !isAssign || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
		return nil, nil, false
	}
	obj, okObj := init.Lhs[0].(*ast.Ident)
	okIdent, okOk := init.Lhs[1].(*ast.Ident)
	assert, okAssert := ast.Unparen(init.Rhs[0]).(*ast.TypeAssertExpr)
	if !okObj || !okOk || !okAssert {
		return nil, nil, false
	}
	x, isIdent := ast.Unparen(assert.X).(*ast.Ident)
	if !isIdent || x.Name != obj.Name {
		return nil, nil, false
	}
	cond, isIdent := ast.Unparen(stmt.Cond).(*ast.Ident)
	if !isIdent || cond.Name != okIdent.Name {
		return nil, nil, false
	}
	return obj, assert, true
}
