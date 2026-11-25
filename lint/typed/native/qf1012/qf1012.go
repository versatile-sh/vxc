// Package qf1012 is staticcheck's QF1012: x.Write([]byte(fmt.Sprintf(...))) where fmt.Fprintf(x, ...) writes the same.
package qf1012

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports Write and WriteString calls fed by fmt.Sprint, Sprintf or Sprintln, with the fix that calls Fprint.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1012",
	Doc:      "Use fmt.Fprintf(x, ...) instead of x.Write(fmt.Sprintf(...))",
	URL:      "https://staticcheck.dev/docs/checks/#QF1012",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var sprints = check.NewSymbols("fmt.Sprint", "fmt.Sprintf", "fmt.Sprintln")

func method(name string, param types.Type) *types.Interface {
	result := types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Typ[types.Int]), types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()))
	sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(types.NewParam(token.NoPos, nil, "", param)), result, false)
	return types.NewInterfaceType([]*types.Func{types.NewFunc(token.NoPos, nil, name, sig)}, nil).Complete()
}

type shape struct {
	wrapped string
	needs   []*types.Interface
}

var shapes = sync.OnceValue(func() map[string]shape {
	writer := method("Write", types.NewSlice(types.Typ[types.Byte]))
	stringWriter := method("WriteString", types.Typ[types.String])
	return map[string]shape{
		"Write":       {"Write([]byte(fmt.%s(...)))", []*types.Interface{writer}},
		"WriteString": {"WriteString(fmt.%s(...))", []*types.Interface{stringWriter, writer}},
	}
})

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "fmt")) || !check.Visible(pass, "fmt") {
		return nil, nil
	}
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || len(call.Args) != 1 {
			return
		}
		s, ok := shapes()[sel.Sel.Name]
		if !ok {
			return
		}
		arg := call.Args[0]
		if sel.Sel.Name == "Write" {
			if arg = converted(arg); arg == nil {
				return
			}
		}
		inner := sprints.Calls(pass.TypesInfo, arg)
		if inner == nil {
			return
		}
		recv := ast.Unparen(sel.X)
		t := pass.TypesInfo.TypeOf(recv)
		if _, ok := types.Unalias(t).(*types.Named); ok && !types.IsInterface(t) {
			t, recv = types.NewPointer(t), &ast.UnaryExpr{Op: token.AND, X: recv}
		}
		for _, iface := range s.needs {
			if !types.Implements(t, iface) {
				return
			}
		}
		name := sprints.Of(pass.TypesInfo, inner.Fun)[len("fmt."):]
		better := "F" + strings.TrimPrefix(name, "S")
		message := fmt.Sprintf("Use fmt.%s(...) instead of "+s.wrapped, better, name)
		text := check.Render(pass.Fset, &ast.CallExpr{
			Fun:  &ast.SelectorExpr{X: ast.NewIdent("fmt"), Sel: ast.NewIdent(better)},
			Args: append([]ast.Expr{recv}, inner.Args...),
		})
		r.Report(call, message, analysis.SuggestedFix{Message: message, TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(text)}}})
	})
	return nil, nil
}

func converted(e ast.Expr) ast.Expr {
	conv, ok := ast.Unparen(e).(*ast.CallExpr)
	if !ok || len(conv.Args) != 1 {
		return nil
	}
	slice, ok := ast.Unparen(conv.Fun).(*ast.ArrayType)
	if !ok || slice.Len != nil {
		return nil
	}
	if elem, ok := ast.Unparen(slice.Elt).(*ast.Ident); !ok || elem.Name != "byte" {
		return nil
	}
	return conv.Args[0]
}
