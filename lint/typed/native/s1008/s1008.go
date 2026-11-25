// Package s1008 is staticcheck's S1008: an if that returns a boolean, followed by the return of the other one.
package s1008

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports "if cond { return true }; return false" at the end of a block, where returning cond says the same.
var Analyzer = &analysis.Analyzer{
	Name:     "S1008",
	Doc:      "Simplify returning boolean expression",
	URL:      "https://staticcheck.dev/docs/checks/#S1008",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var negated = map[token.Token]token.Token{
	token.EQL: token.NEQ, token.NEQ: token.EQL, token.LSS: token.GEQ, token.GEQ: token.LSS, token.GTR: token.LEQ, token.LEQ: token.GTR,
}

var neverNegative = map[string]bool{"len": true, "cap": true, "copy": true}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	var file *ast.File
	var comments ast.CommentMap
	commented := func(n ast.Node) bool {
		if comments == nil {
			comments = ast.NewCommentMap(pass.Fset, file, file.Comments)
		}
		for _, groups := range comments.Filter(n) {
			for _, g := range groups {
				for _, c := range g.List {
					if !strings.HasPrefix(c.Text, "//@ diag") {
						return true
					}
				}
			}
		}
		return false
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.File)(nil), (*ast.BlockStmt)(nil)}, func(n ast.Node) {
		if f, ok := n.(*ast.File); ok {
			file, comments = f, nil
			return
		}
		list := n.(*ast.BlockStmt).List
		if len(list) < 2 {
			return
		}
		first, last := list[len(list)-2], list[len(list)-1]
		if len(list) >= 3 {
			if _, ok := list[len(list)-3].(*ast.IfStmt); ok {
				return
			}
		}
		branch, ok := inner(first).(*ast.IfStmt)
		if !ok || branch.Init != nil || !absent(branch.Else) || len(branch.Body.List) != 1 {
			return
		}
		then, otherwise := boolean(pass.TypesInfo, branch.Body.List[0]), boolean(pass.TypesInfo, last)
		if then == nil || otherwise == nil || then.Name == otherwise.Name {
			return
		}
		cond := ast.Unparen(branch.Cond)
		if op, ok := cond.(*ast.BinaryExpr); ok && negated[op.Op] == token.ILLEGAL {
			return
		}
		if commented(first) || commented(last) {
			return
		}
		simple := cond
		if then.Name == "false" {
			simple = negate(pass.TypesInfo, cond)
		}
		r.ReportHandwritten(first, fmt.Sprintf("should use 'return %s' instead of 'if %s { return %s }; return %s'",
			check.Render(pass.Fset, simple), check.Render(pass.Fset, cond), then.Name, otherwise.Name))
	})
	return nil, nil
}

func inner(s ast.Stmt) ast.Stmt {
	for {
		switch x := s.(type) {
		case *ast.LabeledStmt:
			s = x.Stmt
		case *ast.BlockStmt:
			if len(x.List) != 1 {
				return s
			}
			s = x.List[0]
		default:
			return s
		}
	}
}

func absent(branch ast.Stmt) bool {
	block, ok := branch.(*ast.BlockStmt)
	return branch == nil || ok && block.List == nil
}

func boolean(info *types.Info, s ast.Stmt) *ast.Ident {
	ret, ok := inner(s).(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	id, ok := ast.Unparen(ret.Results[0]).(*ast.Ident)
	if !ok || id.Name != "true" && id.Name != "false" || info.ObjectOf(id) != types.Universe.Lookup(id.Name) {
		return nil
	}
	return id
}

func negate(info *types.Info, e ast.Expr) ast.Expr {
	switch x := e.(type) {
	case *ast.BinaryExpr:
		out := *x
		out.Op = negated[x.Op]
		if call, ok := x.X.(*ast.CallExpr); ok && x.Op == token.GTR && builtin(info, call) && zero(info, x.Y) {
			out.Op = token.EQL
		}
		return &out
	case *ast.Ident, *ast.CallExpr, *ast.IndexExpr, *ast.StarExpr:
		return &ast.UnaryExpr{Op: token.NOT, X: e}
	case *ast.UnaryExpr:
		if x.Op == token.NOT {
			return x.X
		}
		return &ast.UnaryExpr{Op: token.NOT, X: e}
	}
	return &ast.UnaryExpr{Op: token.NOT, X: &ast.ParenExpr{X: e}}
}

func builtin(info *types.Info, call *ast.CallExpr) bool {
	fun := ast.Unparen(call.Fun)
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = x.X
	case *ast.IndexListExpr:
		fun = x.X
	}
	id, ok := fun.(*ast.Ident)
	if !ok {
		return false
	}
	b, ok := info.ObjectOf(id).(*types.Builtin)
	return ok && neverNegative[b.Name()]
}

func zero(info *types.Info, e ast.Expr) bool {
	v, ok := check.IntegerLiteral(info, e)
	return ok && constant.Compare(v, token.EQL, constant.MakeInt64(0))
}
