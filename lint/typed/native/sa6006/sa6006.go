// Package sa6006 is staticcheck's SA6006: io.WriteString of a byte slice converted to a string.
package sa6006

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports io.WriteString(w, string(b)) for a byte slice b.
var Analyzer = &analysis.Analyzer{
	Name:     "SA6006",
	Doc:      "Using io.WriteString to write '[]byte'",
	URL:      "https://staticcheck.dev/docs/checks/#SA6006",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var writeString = check.NewSymbols("io.WriteString")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "io")) || !check.Visible(pass, "io") {
		return nil, nil
	}
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) != 2 {
			return
		}
		conv, ok := ast.Unparen(call.Args[1]).(*ast.CallExpr)
		if !ok {
			return
		}
		arg, ok := check.One(conv.Args)
		if !ok || !check.Builtin(info, conv.Fun, "string") {
			return
		}
		if writeString.Of(info, call.Fun) == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		if !check.StringConvertibleBytes(pass, arg) {
			return
		}
		pass.Report(analysis.Diagnostic{Pos: call.Pos(), End: call.End(), Message: "use io.Writer.Write instead of converting from []byte to string to use io.WriteString"})
	})
	return nil, nil
}
