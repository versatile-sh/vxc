// Package sa1001 is staticcheck's SA1001: a template literal that text/template or html/template cannot parse.
package sa1001

import (
	"go/ast"
	"go/constant"
	htmltemplate "html/template"
	"strings"
	texttemplate "text/template"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the constant argument of template.New(...).Parse(s), text or html, when parsing it fails with an
// "unexpected" or "bad character" error.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1001",
	Doc:      "Invalid template",
	URL:      "https://staticcheck.dev/docs/checks/#SA1001",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	parse = check.NewSymbols("(*text/template.Template).Parse", "(*html/template.Template).Parse")
	start = check.NewSymbols("text/template.New", "html/template.New")
)

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "text/template") && !check.Imports(pass.Pkg, "html/template")) {
		return nil, nil
	}
	info := pass.TypesInfo
	visible := map[string]bool{}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		arg, ok := check.One(call.Args)
		if !ok {
			return
		}
		name := parse.Of(info, call.Fun)
		if name == "" {
			return
		}
		fn := check.Func(info, call.Fun)
		if typeutil.Callee(info, call) != fn {
			return
		}
		path := fn.Pkg().Path()
		shown, ok := visible[path]
		if !ok {
			shown = check.Visible(pass, path)
			visible[path] = shown
		}
		if !shown {
			return
		}
		sel := call.Fun.(*ast.SelectorExpr)
		inner, ok := sel.X.(*ast.CallExpr)
		if !ok || start.Of(info, inner.Fun) == "" {
			return
		}
		tv := info.Types[arg]
		if tv.Value == nil || tv.Value.Kind() != constant.String {
			return
		}
		message := problem(name, constant.StringVal(tv.Value))
		if strings.Contains(message, "unexpected") || strings.Contains(message, "bad character") {
			pass.Report(analysis.Diagnostic{Pos: call.Args[0].Pos(), End: call.Args[0].End(), Message: message})
		}
	})
	return nil, nil
}

func problem(name, s string) string {
	var err error
	if name == "(*text/template.Template).Parse" {
		_, err = texttemplate.New("").Parse(s)
	} else {
		_, err = htmltemplate.New("").Parse(s)
	}
	if err == nil {
		return ""
	}
	return err.Error()
}
