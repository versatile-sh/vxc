// Package s1011 is staticcheck's S1011: a loop that appends the elements of one slice to another one by one.
package s1011

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/facts/purity"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a range loop whose body only appends each element of the ranged slice to another slice of the same
// type, outside generated files, with the fix that appends the whole slice at once.
var Analyzer = &analysis.Analyzer{
	Name:     "S1011",
	Doc:      "Use a single append to concatenate two slices",
	URL:      "https://staticcheck.dev/docs/checks/#S1011",
	Requires: []*analysis.Analyzer{inspect.Analyzer, purity.Analyzer},
	Run:      run,
}

type match struct {
	lhs, x   ast.Expr
	val, idx types.Object
}

func assignment(s ast.Stmt) (*ast.AssignStmt, bool) {
	assign, ok := check.Inner(s).(*ast.AssignStmt)
	return assign, ok
}

func appends(info *types.Info, s ast.Stmt, value func(ast.Expr) bool) (ast.Expr, bool) {
	assign, ok := assignment(s)
	if !ok {
		return nil, false
	}
	lhs, ok := check.One(assign.Lhs)
	if !ok || assign.Tok != token.ASSIGN {
		return nil, false
	}
	rhs, ok := check.One(assign.Rhs)
	if !ok {
		return nil, false
	}
	call, ok := rhs.(*ast.CallExpr)
	if !ok || !check.Builtin(info, call.Fun, "append") || len(call.Args) != 2 {
		return nil, false
	}
	if !check.Same(lhs, call.Args[0]) || !value(call.Args[1]) {
		return nil, false
	}
	return lhs, true
}

func object(info *types.Info, e ast.Expr) (types.Object, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil, false
	}
	return info.ObjectOf(id), true
}

func element(info *types.Info, x ast.Expr, idx types.Object) func(ast.Expr) bool {
	return func(e ast.Expr) bool {
		ix, ok := ast.Unparen(e).(*ast.IndexExpr)
		return ok && check.Same(x, ix.X) && check.Recalls(info, idx, ix.Index)
	}
}

func matches(info *types.Info, rs *ast.RangeStmt) (match, bool) {
	if rs.Key == nil || rs.Body == nil {
		return match{}, false
	}
	x := ast.Unparen(rs.X)
	body := rs.Body.List
	if key, ok := ast.Unparen(rs.Key).(*ast.Ident); ok && key.Name == "_" && len(body) == 1 {
		if val, ok := object(info, rs.Value); ok && rs.Value != nil {
			recalls := func(e ast.Expr) bool { return check.Recalls(info, val, e) }
			if lhs, ok := appends(info, body[0], recalls); ok {
				return match{lhs: lhs, x: x, val: val}, true
			}
		}
	}
	if rs.Value != nil {
		return match{}, false
	}
	idx, ok := object(info, rs.Key)
	if !ok {
		return match{}, false
	}
	switch len(body) {
	case 1:
		if lhs, ok := appends(info, body[0], element(info, x, idx)); ok {
			return match{lhs: lhs, x: x, idx: idx}, true
		}
	case 2:
		def, ok := assignment(body[0])
		if !ok || def.Tok != token.DEFINE {
			return match{}, false
		}
		left, ok := check.One(def.Lhs)
		if !ok {
			return match{}, false
		}
		val, ok := object(info, left)
		if !ok {
			return match{}, false
		}
		right, ok := check.One(def.Rhs)
		if !ok || !element(info, x, idx)(right) {
			return match{}, false
		}
		recalls := func(e ast.Expr) bool { return check.Recalls(info, val, e) }
		if lhs, ok := appends(info, body[1], recalls); ok {
			return match{lhs: lhs, x: x, idx: idx, val: val}, true
		}
	}
	return match{}, false
}

func refersTo(info *types.Info, expr ast.Expr, obj types.Object) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		if obj == info.ObjectOf(id) {
			found = true
			return false
		}
		return true
	})
	return found
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	pure := pass.ResultOf[purity.Analyzer].(*purity.Lookup)
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.RangeStmt)(nil)}, func(node ast.Node) {
		rs := node.(*ast.RangeStmt)
		m, ok := matches(info, rs)
		if !ok {
			return
		}
		if m.val != nil && refersTo(info, m.lhs, m.val) {
			return
		}
		if m.idx != nil && purity.MayHaveSideEffects(info, m.x, pure) {
			return
		}
		if m.idx != nil && refersTo(info, m.lhs, m.idx) {
			return
		}
		if purity.MayHaveSideEffects(info, m.lhs, pure) {
			return
		}
		if !types.Identical(info.TypeOf(m.x), info.TypeOf(m.lhs)) {
			return
		}
		if r.Generated(rs.Pos()) {
			return
		}
		repl := &ast.AssignStmt{
			Lhs: []ast.Expr{m.lhs},
			Tok: token.ASSIGN,
			Rhs: []ast.Expr{
				&ast.CallExpr{
					Fun:      &ast.Ident{Name: "append"},
					Args:     []ast.Expr{m.lhs, m.x},
					Ellipsis: 1,
				},
			},
		}
		text := check.Render(pass.Fset, repl)
		pass.Report(analysis.Diagnostic{
			Pos: rs.Pos(), End: rs.X.End(), Message: fmt.Sprintf("should replace loop with %s", text),
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   "Replace loop with call to append",
				TextEdits: []analysis.TextEdit{{Pos: rs.Pos(), End: rs.End(), NewText: []byte(text)}},
			}},
		})
	})
	return nil, nil
}
