// Package sa4030 is staticcheck's SA4030: a call of math/rand's bounded functions with the bound 1.
package sa4030

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports rand.Intn(1) and its relatives of math/rand and math/rand/v2, functions and methods, which always
// return 0.
var Analyzer = rule.Typed{
	Name:     "SA4030",
	Doc:      "Ineffective attempt at generating random number",
	URL:      "https://staticcheck.dev/docs/checks/#SA4030",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

var bounded = check.NewSymbols(
	"math/rand.Int31n",
	"math/rand.Int63n",
	"math/rand.Intn",
	"(*math/rand.Rand).Int31n",
	"(*math/rand.Rand).Int63n",
	"(*math/rand.Rand).Intn",
	"math/rand/v2.Int32N",
	"math/rand/v2.Int64N",
	"math/rand/v2.IntN",
	"math/rand/v2.N",
	"math/rand/v2.Uint32N",
	"math/rand/v2.Uint64N",
	"math/rand/v2.UintN",
	"(*math/rand/v2.Rand).Int32N",
	"(*math/rand/v2.Rand).Int64N",
	"(*math/rand/v2.Rand).IntN",
	"(*math/rand/v2.Rand).Uint32N",
	"(*math/rand/v2.Rand).Uint64N",
	"(*math/rand/v2.Rand).UintN",
)

func run(pass *rule.Pass) error {
	info := pass.TypesInfo
	visible := map[string]bool{}
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) != 1 {
			return
		}
		if v, ok := check.IntegerLiteral(info, call.Args[0]); !ok || v.String() != "1" {
			return
		}
		name := bounded.Of(info, call.Fun)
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
			shown = check.Visible(pass.Analysis(), path)
			visible[path] = shown
		}
		if !shown {
			return
		}
		pass.Report(rule.Diagnostic{
			Pos: call.Pos(), End: call.End(),
			Message: fmt.Sprintf("%s(n) generates a random value 0 <= x < n; that is, the generated values don't include n; %s therefore always returns 0",
				name, check.Render(pass.Fset, call)),
		})
	})
	return nil
}
