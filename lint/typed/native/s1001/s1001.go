// Package s1001 is staticcheck's S1001: a loop that copies one slice or array into another element by element.
package s1001

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a range or counted for loop whose only statement copies element i of one slice or array into
// element i of another, outside generated files, with the fix that calls copy or assigns the array.
var Analyzer = &analysis.Analyzer{
	Name:     "S1001",
	Doc:      "Replace for loop with call to copy",
	URL:      "https://staticcheck.dev/docs/checks/#S1001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

type loop struct {
	key, value *ast.Ident
	src, dst   ast.Expr
}

func ident(e ast.Expr) (*ast.Ident, bool) {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return id, ok
}

func copies(body *ast.BlockStmt, key *ast.Ident, rhs func(ast.Expr) bool) (ast.Expr, bool) {
	if len(body.List) != 1 {
		return nil, false
	}
	assign, ok := check.Inner(body.List[0]).(*ast.AssignStmt)
	if !ok || assign.Tok != token.ASSIGN {
		return nil, false
	}
	lhs, ok := check.One(assign.Lhs)
	if !ok {
		return nil, false
	}
	index, ok := lhs.(*ast.IndexExpr)
	if !ok || !check.Same(key, index.Index) {
		return nil, false
	}
	value, ok := check.One(assign.Rhs)
	if !ok || !rhs(value) {
		return nil, false
	}
	return ast.Unparen(index.X), true
}

func element(src ast.Expr, key *ast.Ident) func(ast.Expr) bool {
	return func(e ast.Expr) bool {
		index, ok := e.(*ast.IndexExpr)
		return ok && check.Same(src, index.X) && check.Same(key, index.Index)
	}
}

func ranged(stmt *ast.RangeStmt) (loop, bool) {
	if stmt.Tok != token.DEFINE {
		return loop{}, false
	}
	key, ok := ident(stmt.Key)
	if !ok {
		return loop{}, false
	}
	src := ast.Unparen(stmt.X)
	if stmt.Value == nil {
		dst, ok := copies(stmt.Body, key, element(src, key))
		return loop{key: key, src: src, dst: dst}, ok
	}
	value, ok := ident(stmt.Value)
	if !ok {
		return loop{}, false
	}
	dst, ok := copies(stmt.Body, key, func(e ast.Expr) bool { return check.Same(value, e) })
	return loop{key: key, value: value, src: src, dst: dst}, ok
}

func counted(info *types.Info, stmt *ast.ForStmt) (loop, bool) {
	init, ok := stmt.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE {
		return loop{}, false
	}
	lhs, ok := check.One(init.Lhs)
	if !ok {
		return loop{}, false
	}
	key, ok := lhs.(*ast.Ident)
	if !ok {
		return loop{}, false
	}
	rhs, ok := check.One(init.Rhs)
	if !ok {
		return loop{}, false
	}
	if zero, ok := check.IntegerLiteral(info, rhs); !ok || zero.String() != "0" {
		return loop{}, false
	}
	cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || !check.Same(key, cond.X) {
		return loop{}, false
	}
	length, ok := ast.Unparen(cond.Y).(*ast.CallExpr)
	if !ok || len(length.Args) != 1 {
		return loop{}, false
	}
	if name, _ := check.Symbol(info, length.Fun, func(string) bool { return false }); name != "len" {
		return loop{}, false
	}
	src := ast.Unparen(length.Args[0])
	post, ok := stmt.Post.(*ast.IncDecStmt)
	if !ok || post.Tok != token.INC || !check.Same(key, post.X) {
		return loop{}, false
	}
	dst, ok := copies(stmt.Body, key, element(src, key))
	return loop{key: key, src: src, dst: dst}, ok
}

func elType(t types.Type) (el types.Type, isArray bool, isArrayPointer bool, ok bool) {
	switch typ := t.Underlying().(type) {
	case *types.Slice:
		return typ.Elem(), false, false, true
	case *types.Array:
		return typ.Elem(), true, false, true
	case *types.Pointer:
		el, isArray, _, ok = elType(typ.Elem())
		return el, isArray, true, ok
	default:
		return nil, false, false, false
	}
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	isInvariant := func(k, v types.Object, node ast.Expr) bool {
		if check.MayHaveSideEffects(node) {
			return false
		}
		invariant := true
		ast.Inspect(node, func(node ast.Node) bool {
			if node, ok := node.(*ast.Ident); ok {
				obj := info.ObjectOf(node)
				if obj == k || obj == v {
					invariant = false
					return false
				}
			}
			return true
		})
		return invariant
	}
	report := func(node ast.Node, message, fix string, replacement ast.Node) {
		if r.Generated(node.Pos()) {
			return
		}
		var pos, end token.Pos
		switch n := node.(type) {
		case *ast.RangeStmt:
			pos, end = n.Pos(), n.X.End()
		case *ast.ForStmt:
			pos, end = n.For, n.Post.End()
		}
		pass.Report(analysis.Diagnostic{
			Pos: pos, End: end, Message: message,
			SuggestedFixes: []analysis.SuggestedFix{{
				Message:   fix,
				TextEdits: []analysis.TextEdit{{Pos: node.Pos(), End: node.End(), NewText: []byte(check.Render(pass.Fset, replacement))}},
			}},
		})
	}

	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.RangeStmt)(nil), (*ast.ForStmt)(nil)}, func(node ast.Node) {
		var l loop
		var ok bool
		switch n := node.(type) {
		case *ast.RangeStmt:
			l, ok = ranged(n)
		case *ast.ForStmt:
			l, ok = counted(info, n)
		}
		if !ok {
			return
		}
		src, dst := l.src, l.dst

		k := info.ObjectOf(l.key)
		var v types.Object
		if l.value != nil {
			v = info.ObjectOf(l.value)
		}
		if !isInvariant(k, v, dst) || !isInvariant(k, v, src) {
			return
		}

		Tsrc := info.TypeOf(src)
		Tdst := info.TypeOf(dst)
		TsrcElem, TsrcArray, TsrcPointer, ok := elType(Tsrc)
		if !ok {
			return
		}
		if TsrcPointer {
			Tsrc = Tsrc.Underlying().(*types.Pointer).Elem()
		}
		TdstElem, TdstArray, TdstPointer, ok := elType(Tdst)
		if !ok {
			return
		}
		if TdstPointer {
			Tdst = Tdst.Underlying().(*types.Pointer).Elem()
		}
		if !types.Identical(TsrcElem, TdstElem) {
			return
		}

		if TsrcArray && TdstArray && types.Identical(Tsrc, Tdst) {
			if TsrcPointer {
				src = &ast.StarExpr{X: src}
			}
			if TdstPointer {
				dst = &ast.StarExpr{X: dst}
			}
			report(node, "should copy arrays using assignment instead of using a loop", "Replace loop with assignment",
				&ast.AssignStmt{Lhs: []ast.Expr{dst}, Rhs: []ast.Expr{src}, Tok: token.ASSIGN})
			return
		}
		tv, err := types.Eval(pass.Fset, pass.Pkg, node.Pos(), "copy")
		if err != nil || !tv.IsBuiltin() {
			return
		}
		to, from := "to", "from"
		if TsrcArray {
			from = "from[:]"
			src = &ast.SliceExpr{X: src}
		}
		if TdstArray {
			to = "to[:]"
			dst = &ast.SliceExpr{X: dst}
		}
		report(node, fmt.Sprintf("should use copy(%s, %s) instead of a loop", to, from), "Replace loop with call to copy()",
			&ast.CallExpr{Fun: &ast.Ident{Name: "copy"}, Args: []ast.Expr{dst, src}})
	})
	return nil, nil
}
