// Package s1002 is staticcheck's S1002: a boolean compared with the constant true or false.
package s1002

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports x == true, x != false and their mirrored forms, outside tests and generated files, with the fix
// that drops the comparison.
var Analyzer = &analysis.Analyzer{
	Name:     "S1002",
	Doc:      "Omit comparison with boolean constant",
	URL:      "https://staticcheck.dev/docs/checks/#S1002",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func boolConst(info *types.Info, e ast.Expr) (bool, bool) {
	id, ok := e.(*ast.Ident)
	if !ok {
		return false, false
	}
	c, ok := info.ObjectOf(id).(*types.Const)
	if !ok {
		return false, false
	}
	basic, ok := c.Type().(*types.Basic)
	if !ok || basic.Kind() != types.UntypedBool && basic.Kind() != types.Bool {
		return false, false
	}
	return constant.BoolVal(c.Val()), true
}

func boolean(t types.Type) bool {
	terms := check.Terms(t)
	if len(terms) == 0 {
		return false
	}
	for _, u := range terms {
		if basic, ok := u.(*types.Basic); !ok || basic.Kind() != types.Bool {
			return false
		}
	}
	return true
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		if f := pass.Fset.File(n.Pos()); f != nil && strings.HasSuffix(f.Name(), "_test.go") {
			return
		}
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return
		}
		val, other := false, ast.Expr(nil)
		if v, ok := boolConst(info, bin.X); ok {
			val, other = v, bin.Y
		} else if v, ok := boolConst(info, bin.Y); ok {
			val, other = v, bin.X
		} else {
			return
		}
		if !boolean(info.TypeOf(other)) {
			return
		}
		op := ""
		if bin.Op == token.EQL && !val || bin.Op == token.NEQ && val {
			op = "!"
		}
		s := op + check.Render(pass.Fset, other)
		l1 := len(s)
		s = strings.TrimLeft(s, "!")
		if (l1-len(s))%2 == 1 {
			s = "!" + s
		}
		r.ReportHandwritten(bin, fmt.Sprintf("should omit comparison to bool constant, can be simplified to %s", s),
			analysis.SuggestedFix{Message: "Simplify bool comparison", TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(s)}}})
	})
	return nil, nil
}
