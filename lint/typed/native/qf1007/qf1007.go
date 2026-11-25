// Package qf1007 is staticcheck's QF1007: x := false followed by if c { x = true }, which one declaration says.
package qf1007

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a boolean declaration followed by an if statement that only assigns it the other constant, with the
// fix that declares it from the condition.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1007",
	Doc:      "Merge conditional assignment into variable declaration",
	URL:      "https://staticcheck.dev/docs/checks/#QF1007",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func constant(info *types.Info, e ast.Expr) (*ast.Ident, string, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok || id.Name != "true" && id.Name != "false" || info.ObjectOf(id) != types.Universe.Lookup(id.Name) {
		return nil, "", false
	}
	return id, id.Name, true
}

func assigned(info *types.Info, s ast.Stmt, tok token.Token) (types.Object, *ast.Ident, string, bool) {
	assign, ok := check.Inner(s).(*ast.AssignStmt)
	if !ok || assign.Tok != tok {
		return nil, nil, "", false
	}
	lhs, ok := check.One(assign.Lhs)
	if !ok {
		return nil, nil, "", false
	}
	x, ok := lhs.(*ast.Ident)
	if !ok {
		return nil, nil, "", false
	}
	rhs, ok := check.One(assign.Rhs)
	if !ok {
		return nil, nil, "", false
	}
	value, b, ok := constant(info, rhs)
	return info.ObjectOf(x), value, b, ok
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.FuncDecl)(nil), (*ast.FuncLit)(nil)}, func(n ast.Node) {
		var body *ast.BlockStmt
		switch fn := n.(type) {
		case *ast.FuncDecl:
			body = fn.Body
		case *ast.FuncLit:
			body = fn.Body
		}
		if body == nil || len(body.List) < 2 {
			return
		}
		for i, first := range body.List[:len(body.List)-1] {
			second := body.List[i+1]
			x1, value, b1, ok := assigned(info, first, token.DEFINE)
			if !ok {
				continue
			}
			ifStmt, ok := check.Inner(second).(*ast.IfStmt)
			if !ok || ifStmt.Init != nil || !check.Absent(ifStmt.Else) || len(ifStmt.Body.List) != 1 {
				continue
			}
			x2, _, b2, ok := assigned(info, ifStmt.Body.List[0], token.ASSIGN)
			if !ok || x1 != x2 || b1 == b2 {
				continue
			}
			v := ast.Unparen(ifStmt.Cond)
			if b1 == "true" {
				v = &ast.UnaryExpr{Op: token.NOT, X: v}
			}
			pass.Report(analysis.Diagnostic{
				Pos: first.Pos(), End: first.End(),
				Message: "could merge conditional assignment into variable declaration",
				SuggestedFixes: []analysis.SuggestedFix{{
					Message: "Merge conditional assignment into variable declaration",
					TextEdits: []analysis.TextEdit{
						{Pos: value.Pos(), End: value.End(), NewText: []byte(check.Render(pass.Fset, v))},
						{Pos: second.Pos(), End: second.End()},
					},
				}},
			})
		}
	})
	return nil, nil
}
