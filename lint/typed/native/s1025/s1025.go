// Package s1025 is staticcheck's S1025 (honnef.co/go/tools v0.8.2) as vxc code: fmt.Sprintf("%s", x) of an argument
// that is a string, a Stringer, or converts to a string.
package s1025

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports fmt.Sprintf("%s", x) where x is a Stringer, a string, a type whose underlying type is string or a
// byte slice, with the fix that calls String or converts, outside generated files except for a Stringer.
var Analyzer = &analysis.Analyzer{
	Name:     "S1025",
	Doc:      `Don't use fmt.Sprintf("%s", x) unnecessarily`,
	URL:      "https://staticcheck.dev/docs/checks/#S1025",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var (
	sprintf  = check.NewSymbols("fmt.Sprintf")
	stringer = types.NewInterfaceType([]*types.Func{
		types.NewFunc(token.NoPos, nil, "String", types.NewSignatureType(nil, nil, nil, nil, types.NewTuple(types.NewVar(token.NoPos, nil, "", types.Typ[types.String])), false)),
	}, nil).Complete()
)

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "fmt")) || !check.Visible(pass, "fmt") {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		node := n.(*ast.CallExpr)
		if len(node.Args) != 2 || sprintf.Of(info, node.Fun) == "" {
			return
		}
		format, arg := ast.Unparen(node.Args[0]), ast.Unparen(node.Args[1])
		val := info.Types[format].Value
		if val == nil || val.Kind() != constant.String || constant.StringVal(val) != "%s" {
			return
		}
		typ := info.TypeOf(arg)
		if _, ok := types.Unalias(typ).(*types.TypeParam); ok {
			return
		}

		if typeutil.IsTypeWithName(typ, "reflect.Value") {
			return
		}

		if isFormatter(typ) {
			return
		}

		if types.Implements(typ, stringer) {
			replacement := &ast.CallExpr{Fun: &ast.SelectorExpr{X: arg, Sel: &ast.Ident{Name: "String"}}}
			r.Report(node, "should use String() instead of fmt.Sprintf", fix("Replace with call to String method", node, replacement, pass))
		} else if types.Unalias(typ) == types.Universe.Lookup("string").Type() {
			r.ReportHandwritten(node, "the argument is already a string, there's no need to use fmt.Sprintf", fix("Remove unnecessary call to fmt.Sprintf", node, arg, pass))
		} else if typ.Underlying() == types.Universe.Lookup("string").Type() {
			replacement := &ast.CallExpr{Fun: &ast.Ident{Name: "string"}, Args: []ast.Expr{arg}}
			r.ReportHandwritten(node, "the argument's underlying type is a string, should use a simple conversion instead of fmt.Sprintf", fix("Replace with conversion to string", node, replacement, pass))
		} else if check.StringConvertibleBytes(pass, arg) {
			replacement := &ast.CallExpr{Fun: &ast.Ident{Name: "string"}, Args: []ast.Expr{arg}}
			r.ReportHandwritten(node, "the argument's underlying type is a slice of bytes, should use a simple conversion instead of fmt.Sprintf", fix("Replace with conversion to string", node, replacement, pass))
		}
	})
	return nil, nil
}

func fix(message string, old, replacement ast.Node, pass *analysis.Pass) analysis.SuggestedFix {
	return analysis.SuggestedFix{Message: message, TextEdits: []analysis.TextEdit{{Pos: old.Pos(), End: old.End(), NewText: []byte(check.Render(pass.Fset, replacement))}}}
}

func isFormatter(T types.Type) bool {
	sel := types.NewMethodSet(T).Lookup(nil, "Format")
	if sel == nil {
		return false
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 2 {
		return false
	}
	return sig.Results().Len() == 0
}
