// Package s1031 is staticcheck's S1031: a nil check around a range loop, which does nothing over a nil slice or map.
package s1031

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

// Analyzer reports if x != nil { for ... range x { ... } } over a slice or map, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1031",
	Doc:      "Omit redundant nil check around loop",
	URL:      "https://staticcheck.dev/docs/checks/#S1031",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func ranged(t types.Type) bool {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return false
	}
	for _, u := range terms {
		switch u.(type) {
		case *types.Slice, *types.Map:
		case *types.TypeParam, *types.Chan, *types.Pointer, *types.Signature:
			return false
		default:
			panic(fmt.Sprintf("unhandled type %T", u))
		}
	}
	return true
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node) {
		stmt := n.(*ast.IfStmt)
		if stmt.Init != nil || !check.Absent(stmt.Else) || len(stmt.Body.List) != 1 {
			return
		}
		cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ || !check.Builtin(info, cond.Y, "nil") {
			return
		}
		id, ok := ast.Unparen(cond.X).(*ast.Ident)
		if !ok {
			return
		}
		x := info.ObjectOf(id)
		loop, ok := check.Inner(stmt.Body.List[0]).(*ast.RangeStmt)
		if !ok || !check.Recalls(info, x, loop.X) || !ranged(x.Type()) {
			return
		}
		if !r.Generated(stmt.Pos()) {
			pos, end := check.ShortRange(stmt)
			pass.Report(analysis.Diagnostic{Pos: pos, End: end, Message: "unnecessary nil check around range"})
		}
	})
	return nil, nil
}
