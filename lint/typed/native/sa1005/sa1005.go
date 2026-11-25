// Package sa1005 is staticcheck's SA1005: exec.Command whose program name looks like a shell command.
package sa1005

import (
	"go/ast"
	"go/constant"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the first argument of exec.Command when it is a constant string with a space and neither a slash
// nor a backslash.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1005",
	Doc:      "Invalid first argument to 'exec.Command'",
	URL:      "https://staticcheck.dev/docs/checks/#SA1005",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var command = check.NewSymbols("os/exec.Command")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "os/exec")) || !check.Visible(pass, "os/exec") {
		return nil, nil
	}
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) == 0 || command.Of(info, call.Fun) == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		arg := ast.Unparen(call.Args[0])
		tv := info.Types[arg]
		if tv.Value == nil || tv.Value.Kind() != constant.String {
			return
		}
		val := constant.StringVal(tv.Value)
		if !strings.Contains(val, " ") || strings.Contains(val, `\`) || strings.Contains(val, "/") {
			return
		}
		pass.Report(analysis.Diagnostic{Pos: arg.Pos(), End: arg.End(),
			Message: "first argument to exec.Command looks like a shell command, but a program name or path are expected"})
	})
	return nil, nil
}
