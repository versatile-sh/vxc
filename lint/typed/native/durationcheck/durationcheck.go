// Package durationcheck reports a multiplication of two durations, the charithe/durationcheck analyzer.
package durationcheck

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// Analyzer reports a multiplication of two durations.
var Analyzer = &analysis.Analyzer{
	Name:     "durationcheck",
	Doc:      "check for two durations multiplied together",
	Run:      run,
	Requires: []*analysis.Analyzer{inspect.Analyzer},
}

func run(pass *analysis.Pass) (interface{}, error) {

	if !hasImport(pass.Pkg, "time") {
		return nil, nil
	}

	inspect := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeTypes := []ast.Node{
		(*ast.BinaryExpr)(nil),
		(*ast.AssignStmt)(nil),
	}

	inspect.Preorder(nodeTypes, check(pass))

	return nil, nil
}

func hasImport(pkg *types.Package, importPath string) bool {
	for _, imp := range pkg.Imports() {
		if imp.Path() == importPath {
			return true
		}
	}

	return false
}

func check(pass *analysis.Pass) func(ast.Node) {
	return func(node ast.Node) {
		switch expr := node.(type) {
		case *ast.BinaryExpr:
			checkBinaryExpr(pass, expr)
		case *ast.AssignStmt:
			if expr.Tok != token.MUL_ASSIGN {
				return
			}

			if len(expr.Lhs) != 1 || len(expr.Rhs) != 1 {
				return
			}
			checkBinaryExpr(pass, &ast.BinaryExpr{
				X:     expr.Lhs[0],
				OpPos: expr.TokPos,
				Op:    expr.Tok,
				Y:     expr.Rhs[0],
			})
		}
	}
}

func checkBinaryExpr(pass *analysis.Pass, expr *ast.BinaryExpr) {

	if expr.Op != token.MUL && expr.Op != token.MUL_ASSIGN {
		return
	}

	x, xOK := pass.TypesInfo.Types[expr.X]
	y, yOK := pass.TypesInfo.Types[expr.Y]

	if !xOK || !yOK {
		return
	}

	if isDuration(x.Type) && isDuration(y.Type) {

		if isUnacceptableExpr(pass, expr.X) && isUnacceptableExpr(pass, expr.Y) {
			pass.Reportf(expr.Pos(), "Multiplication of durations: `%s`", formatNode(expr))
		}
	}
}

func isDuration(x types.Type) bool {
	return x.String() == "time.Duration" || x.String() == "*time.Duration"
}

func isUnacceptableExpr(pass *analysis.Pass, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.BasicLit:
		return false
	case *ast.Ident:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.CallExpr:
		return !isAcceptableCast(pass, e)
	case *ast.BinaryExpr:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.UnaryExpr:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.SelectorExpr:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.StarExpr:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.ParenExpr:
		return !isAcceptableNestedExpr(pass, e)
	case *ast.IndexExpr:
		return !isAcceptableNestedExpr(pass, e)
	default:
		return true
	}
}

func isAcceptableCast(pass *analysis.Pass, e *ast.CallExpr) bool {

	if len(e.Args) != 1 {
		return false
	}

	if !isAcceptableNestedExpr(pass, e.Args[0]) {
		return false
	}

	selector, ok := e.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}

	return isDurationCast(selector)
}

func isDurationCast(selector *ast.SelectorExpr) bool {
	pkg, ok := selector.X.(*ast.Ident)
	if !ok {
		return false
	}

	if pkg.Name != "time" {
		return false
	}

	return selector.Sel.Name == "Duration"
}

func isAcceptableNestedExpr(pass *analysis.Pass, n ast.Expr) bool {
	switch e := n.(type) {
	case *ast.BasicLit:
		return true
	case *ast.BinaryExpr:
		return isAcceptableNestedExpr(pass, e.X) && isAcceptableNestedExpr(pass, e.Y)
	case *ast.UnaryExpr:
		return isAcceptableNestedExpr(pass, e.X)
	case *ast.Ident:
		return isAcceptableIdent(pass, e)
	case *ast.CallExpr:
		if isAcceptableCast(pass, e) {
			return true
		}
		t := pass.TypesInfo.TypeOf(e)
		return !isDuration(t)
	case *ast.SelectorExpr:
		return isAcceptableNestedExpr(pass, e.X) && isAcceptableIdent(pass, e.Sel)
	case *ast.StarExpr:
		return isAcceptableNestedExpr(pass, e.X)
	case *ast.ParenExpr:
		return isAcceptableNestedExpr(pass, e.X)
	case *ast.IndexExpr:
		t := pass.TypesInfo.TypeOf(e)
		return !isDuration(t)
	default:
		return false
	}
}

func isAcceptableIdent(pass *analysis.Pass, ident *ast.Ident) bool {
	obj := pass.TypesInfo.ObjectOf(ident)
	return !isDuration(obj.Type())
}

func formatNode(node ast.Node) string {
	buf := new(bytes.Buffer)
	if err := format.Node(buf, token.NewFileSet(), node); err != nil {
		return ""
	}

	return buf.String()
}
