// Package sa1013 is staticcheck's SA1013: io.Seeker.Seek called with a whence constant as its offset.
package sa1013

import (
	"go/ast"
	"go/token"
	"go/types"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x.Seek(io.SeekStart, n) and the other io.Seek* constants as first argument of a method with
// io.Seeker's signature, with the fix that swaps the two arguments.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1013",
	Doc:      "io.Seeker.Seek is being called with the whence constant as the first argument, but it should be the second",
	URL:      "https://staticcheck.dev/docs/checks/#SA1013",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var seek = sync.OnceValue(func() *types.Signature {
	return types.NewSignatureType(nil, nil, nil,
		types.NewTuple(
			types.NewParam(token.NoPos, nil, "", types.Typ[types.Int64]),
			types.NewParam(token.NoPos, nil, "", types.Typ[types.Int]),
		),
		types.NewTuple(
			types.NewParam(token.NoPos, nil, "", types.Typ[types.Int64]),
			types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
		),
		false)
})

func whence(info *types.Info, e ast.Expr) bool {
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	if name := sel.Sel.Name; check.Rejects(name != "SeekStart" && name != "SeekCurrent" && name != "SeekEnd") {
		return false
	}
	switch name, _ := check.Symbol(info, sel.Sel, func(string) bool { return false }); name {
	case "io.SeekStart", "io.SeekCurrent", "io.SeekEnd":
		return true
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "io")) || !check.Visible(pass, "io") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) != 2 {
			return
		}
		fun, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || fun.Sel.Name != "Seek" {
			return
		}
		arg1, arg2 := ast.Unparen(call.Args[0]), ast.Unparen(call.Args[1])
		if !whence(info, arg1) {
			return
		}
		sel, ok := info.Selections[fun]
		if !ok || sel.Kind() != types.MethodVal || !types.Identical(sel.Type(), seek()) {
			return
		}
		swapped := &ast.CallExpr{Fun: fun, Args: []ast.Expr{arg2, arg1}}
		r.Report(call, "the first argument of io.Seeker is the offset, but an io.Seek* constant is being used instead",
			analysis.SuggestedFix{Message: "Swap arguments", TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, swapped))}}})
	})
	return nil, nil
}
