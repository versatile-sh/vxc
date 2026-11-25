// Package qf1010 is staticcheck's QF1010: a slice of bytes printed as a list of numbers where its text was meant.
package qf1010

import (
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"sync"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a byte slice passed to a fmt or log print function, with the fix that converts it to a string.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1010",
	Doc:      "Convert slice of bytes to string when printing it",
	URL:      "https://staticcheck.dev/docs/checks/#QF1010",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var printers = check.NewSymbols(
	"fmt.Print", "fmt.Println", "fmt.Sprint", "fmt.Sprintln", "fmt.Fprint", "fmt.Fprintln",
	"log.Fatal", "log.Fatalln", "log.Panic", "log.Panicln", "log.Print", "log.Println",
	"(*log.Logger).Fatal", "(*log.Logger).Fatalln", "(*log.Logger).Panic", "(*log.Logger).Panicln", "(*log.Logger).Print", "(*log.Logger).Println",
)

var skipped = map[string]int{"fmt.Fprint": 1, "fmt.Fprintln": 1}

var stringer = sync.OnceValue(func() *types.Interface {
	return types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewParam(token.NoPos, nil, "", types.Typ[types.String])), false)),
	}, nil).Complete()
})

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if check.Rejects(len(call.Args) == 0) {
			return
		}
		callee := printers.Of(pass.TypesInfo, call.Fun)
		if callee == "" || len(call.Args) < skipped[callee] {
			return
		}
		for _, arg := range call.Args[skipped[callee]:] {
			if !bytesAsText(pass, arg) || types.Implements(pass.TypesInfo.TypeOf(arg), stringer()) {
				continue
			}
			if !check.Visible(pass, "fmt") && !check.Visible(pass, "log") {
				return
			}
			text := check.Render(pass.Fset, &ast.CallExpr{Fun: &ast.Ident{Name: "string"}, Args: []ast.Expr{arg}})
			r.Report(arg, "could convert argument to string", analysis.SuggestedFix{
				Message:   "Convert argument to string",
				TextEdits: []analysis.TextEdit{{Pos: arg.Pos(), End: arg.End(), NewText: []byte(text)}},
			})
		}
	})
	return nil, nil
}

func bytesAsText(pass *analysis.Pass, e ast.Expr) bool {
	s, ok := pass.TypesInfo.TypeOf(e).Underlying().(*types.Slice)
	if !ok {
		return false
	}
	elem := types.Unalias(s.Elem())
	if version.Compare(pass.TypesInfo.FileVersions[check.File(pass, e.Pos())], "go1.18") >= 0 {
		elem = elem.Underlying()
	}
	return types.Identical(elem, types.Typ[types.Byte])
}
