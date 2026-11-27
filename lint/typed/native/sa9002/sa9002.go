// Package sa9002 is staticcheck's SA9002: a file mode written as a decimal literal that looks octal.
package sa9002

import (
	"fmt"
	"go/ast"
	"strconv"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a three-digit decimal literal of type os.FileMode or io/fs.FileMode passed to a call, with the fix
// that makes it octal.
var Analyzer = rule.Typed{
	Name:     "SA9002",
	Doc:      "Using a non-octal os.FileMode that looks like it was meant to be in octal.",
	URL:      "https://staticcheck.dev/docs/checks/#SA9002",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func octal(b byte) bool { return b >= '0' && b <= '7' }

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		for _, arg := range n.(*ast.CallExpr).Args {
			lit, ok := arg.(*ast.BasicLit)
			if !ok || check.Rejects(len(lit.Value) != 3) {
				continue
			}
			t := pass.TypesInfo.TypeOf(lit)
			if !check.TypeNamed(t, "os.FileMode") && !check.TypeNamed(t, "io/fs.FileMode") {
				continue
			}
			v := lit.Value
			if len(v) != 3 || v[0] == '0' || !octal(v[0]) || !octal(v[1]) || !octal(v[2]) {
				continue
			}
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				continue
			}
			pass.Report(rule.Diagnostic{
				Pos: arg.Pos(), End: arg.End(),
				Message: fmt.Sprintf("file mode '%s' evaluates to %#o; did you mean '0%s'?", v, n, v),
				SuggestedFixes: []rule.SuggestedFix{{
					Message:   "Fix octal literal",
					TextEdits: []rule.TextEdit{{Pos: arg.Pos(), End: arg.End(), NewText: []byte("0" + v)}},
				}},
			})
		}
	})
	return nil
}
