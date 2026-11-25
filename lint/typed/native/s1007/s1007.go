// Package s1007 is staticcheck's S1007: a regular expression written as an interpreted string full of escaped
// backslashes.
package s1007

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports regexp.Compile and regexp.MustCompile called with an interpreted string literal whose only escapes
// are escaped backslashes, outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1007",
	Doc:      "Simplify regular expression by using raw string literal",
	URL:      "https://staticcheck.dev/docs/checks/#S1007",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var compile = check.NewSymbols("regexp.MustCompile", "regexp.Compile")

func raw(val string) bool {
	if val[0] != '"' || !strings.Contains(val, `\\`) || strings.Contains(val, "`") {
		return false
	}
	bs := false
	for _, c := range val {
		if !bs && c == '\\' {
			bs = true
			continue
		}
		if bs && c == '\\' {
			bs = false
			continue
		}
		if bs {
			return false
		}
	}
	return true
}

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "regexp")) || !check.Visible(pass, "regexp") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		arg, ok := check.One(call.Args)
		if !ok {
			return
		}
		lit, ok := arg.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return
		}
		name := compile.Of(info, call.Fun)
		if name == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) || !raw(lit.Value) {
			return
		}
		r.ReportHandwritten(lit, fmt.Sprintf("should use raw string (`...`) with %s to avoid having to escape twice", name))
	})
	return nil, nil
}
