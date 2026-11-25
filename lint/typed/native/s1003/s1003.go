// Package s1003 is staticcheck's S1003: strings.Index and friends compared with -1 or 0, which strings.Contains and
// friends say directly.
package s1003

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports strings.Index, IndexAny and IndexRune (or bytes's, by the identifier's name alone) compared with -1
// or 0 only to ask whether there is a match, outside generated files, with the fix that calls Contains and friends.
var Analyzer = &analysis.Analyzer{
	Name:     "S1003",
	Doc:      "Replace call to strings.Index with strings.Contains",
	URL:      "https://staticcheck.dev/docs/checks/#S1003",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func contains(name string) string {
	switch name {
	case "IndexRune":
		return "ContainsRune"
	case "IndexAny":
		return "ContainsAny"
	case "Index":
		return "Contains"
	}
	return ""
}

func positive(value int64, op token.Token) (bool, bool) {
	switch value {
	case -1:
		switch op {
		case token.GTR, token.NEQ:
			return true, true
		case token.EQL:
			return false, true
		}
	case 0:
		switch op {
		case token.GEQ:
			return true, true
		case token.LSS:
			return false, true
		}
	}
	return false, false
}

func integer(info *types.Info, e ast.Expr) (int64, bool) {
	tv := info.Types[e]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(tv.Value)
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.BinaryExpr)(nil)}, func(n ast.Node) {
		bin := n.(*ast.BinaryExpr)
		switch bin.Op {
		case token.GEQ, token.GTR, token.NEQ, token.LSS, token.EQL:
		default:
			return
		}
		call, ok := bin.X.(*ast.CallExpr)
		if !ok {
			return
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return
		}
		pkg, ok := sel.X.(*ast.Ident)
		if !ok || pkg.Name != "strings" && pkg.Name != "bytes" {
			return
		}
		name := contains(sel.Sel.Name)
		if name == "" {
			return
		}
		value, ok := integer(info, bin.Y)
		if !ok {
			return
		}
		b, ok := positive(value, bin.Op)
		if !ok {
			return
		}
		var e ast.Expr = &ast.CallExpr{Fun: &ast.SelectorExpr{X: pkg, Sel: &ast.Ident{Name: name}}, Args: call.Args}
		if !b {
			e = &ast.UnaryExpr{Op: token.NOT, X: e}
		}
		rendered := check.Render(pass.Fset, e)
		r.ReportHandwritten(bin, fmt.Sprintf("should use %s instead", rendered),
			analysis.SuggestedFix{Message: fmt.Sprintf("Simplify use of %s", check.Render(pass.Fset, call.Fun)), TextEdits: []analysis.TextEdit{{Pos: bin.Pos(), End: bin.End(), NewText: []byte(rendered)}}})
	})
	return nil, nil
}
