// Package s1039 is staticcheck's S1039: fmt.Sprint or fmt.Sprintf of a single string literal.
package s1039

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports fmt.Sprint("...") and fmt.Sprintf("...") without a % in the literal, outside generated files, with
// the fix that keeps the literal alone.
var Analyzer = &analysis.Analyzer{
	Name:     "S1039",
	Doc:      "Unnecessary use of fmt.Sprint",
	URL:      "https://staticcheck.dev/docs/checks/#S1039",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var sprints = check.NewSymbols("fmt.Sprint", "fmt.Sprintf")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "fmt")) || !check.Visible(pass, "fmt") {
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
		if sprints.Of(info, call.Fun) == "" {
			return
		}
		name := check.Func(info, call.Fun).Name()
		if name == "Sprintf" && strings.ContainsRune(lit.Value, '%') {
			return
		}
		r.ReportHandwritten(call, fmt.Sprintf("unnecessary use of fmt.%s", name),
			analysis.SuggestedFix{Message: "Replace with string literal", TextEdits: []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(check.Render(pass.Fset, lit))}}})
	})
	return nil, nil
}
