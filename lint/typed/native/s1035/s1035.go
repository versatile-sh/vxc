// Package s1035 is staticcheck's S1035: http.CanonicalHeaderKey on the key passed to a method of http.Header, which
// canonicalizes it already.
package s1035

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a call of http.CanonicalHeaderKey as the first argument of Add, Del, Get or Set of http.Header,
// outside generated files, with the fix that passes its argument instead.
var Analyzer = &analysis.Analyzer{
	Name:     "S1035",
	Doc:      "Redundant call to net/http.CanonicalHeaderKey in method call on net/http.Header",
	URL:      "https://staticcheck.dev/docs/checks/#S1035",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	methods   = check.NewSymbols("(net/http.Header).Add", "(net/http.Header).Del", "(net/http.Header).Get", "(net/http.Header).Set")
	canonical = check.NewSymbols("net/http.CanonicalHeaderKey")
)

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "net/http")) || !check.Visible(pass, "net/http") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) == 0 {
			return
		}
		arg := canonical.Calls(info, call.Args[0])
		if arg == nil {
			return
		}
		name := methods.Of(info, call.Fun)
		if name == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		r.ReportHandwritten(arg, fmt.Sprintf("calling net/http.CanonicalHeaderKey on the 'key' argument of %s is redundant", name),
			analysis.SuggestedFix{Message: "Remove call to CanonicalHeaderKey", TextEdits: []analysis.TextEdit{{Pos: arg.Pos(), End: arg.End(), NewText: []byte(check.Render(pass.Fset, arg.Args[0]))}}})
	})
	return nil, nil
}
