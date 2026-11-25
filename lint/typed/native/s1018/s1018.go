// Package s1018 is staticcheck's S1018: a loop that slides the elements of a slice, which copy does.
package s1018

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports for i := 0; i < n; i++ { bs[i] = bs[offset+i] } over a slice outside generated files, with the fix
// that calls copy(bs[:n], bs[offset:]).
var Analyzer = &analysis.Analyzer{
	Name:     "S1018",
	Doc:      `Use "copy" for sliding elements`,
	URL:      "https://staticcheck.dev/docs/checks/#S1018",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func ident(e ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(e).(*ast.Ident)
	return id
}

func one(list []ast.Expr) ast.Expr {
	x, _ := check.One(list)
	return x
}

func named(e ast.Expr, as *ast.Ident) bool {
	id := ident(e)
	return id != nil && id.Name == as.Name
}

type slide struct {
	slice, limit, offset *ast.Ident
}

func match(info *types.Info, n *ast.ForStmt) (slide, bool) {
	init, ok := n.Init.(*ast.AssignStmt)
	if !ok {
		return slide{}, false
	}
	i := ident(one(init.Lhs))
	if i == nil {
		return slide{}, false
	}
	if v, ok := check.IntegerLiteral(info, one(init.Rhs)); !ok || v.String() != "0" {
		return slide{}, false
	}
	cond, ok := ast.Unparen(n.Cond).(*ast.BinaryExpr)
	if !ok || !named(cond.X, i) || cond.Op != token.LSS {
		return slide{}, false
	}
	limit := ident(cond.Y)
	if limit == nil {
		return slide{}, false
	}
	post, ok := n.Post.(*ast.IncDecStmt)
	if !ok || !named(post.X, i) || post.Tok != token.INC || len(n.Body.List) != 1 {
		return slide{}, false
	}
	body, ok := check.Inner(n.Body.List[0]).(*ast.AssignStmt)
	if !ok {
		return slide{}, false
	}
	dst, ok := one(body.Lhs).(*ast.IndexExpr)
	if !ok {
		return slide{}, false
	}
	slice := ident(dst.X)
	if slice == nil || !named(dst.Index, i) || body.Tok != token.ASSIGN {
		return slide{}, false
	}
	src, ok := one(body.Rhs).(*ast.IndexExpr)
	if !ok || !named(src.X, slice) {
		return slide{}, false
	}
	sum, ok := ast.Unparen(src.Index).(*ast.BinaryExpr)
	if !ok {
		return slide{}, false
	}
	offset := ident(sum.X)
	if offset == nil || sum.Op != token.ADD || !named(sum.Y, i) {
		return slide{}, false
	}
	return slide{slice, limit, offset}, true
}

func slices(t types.Type) bool {
	terms := check.Terms(t)
	for _, u := range terms {
		if _, ok := u.(*types.Slice); !ok {
			return false
		}
	}
	return len(terms) != 0
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ForStmt)(nil)}, func(n ast.Node) {
		loop := n.(*ast.ForStmt)
		m, ok := match(info, loop)
		if !ok || !slices(info.TypeOf(m.slice)) || r.Generated(loop.Pos()) {
			return
		}
		replacement := &ast.CallExpr{
			Fun: &ast.Ident{Name: "copy"},
			Args: []ast.Expr{
				&ast.SliceExpr{X: m.slice, High: m.limit},
				&ast.SliceExpr{X: m.slice, Low: m.offset},
			},
		}
		pass.Report(analysis.Diagnostic{
			Pos: loop.For, End: loop.Post.End(),
			Message: "should use copy() instead of loop for sliding slice elements",
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Use copy() instead of loop",
				TextEdits: []analysis.TextEdit{{Pos: loop.Pos(), End: loop.End(), NewText: []byte(check.Render(pass.Fset, replacement))}},
			}},
		})
	})
	return nil, nil
}
