// Package sa1008 is staticcheck's SA1008: a non-canonical constant key read from an http.Header map.
package sa1008

import (
	"fmt"
	"go/ast"
	"go/constant"
	"net/http"
	"strconv"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports h["key"] on an http.Header when the constant key is not in canonical form, with a fix for a literal
// or an identifier; an assignment to a header entry is not looked into.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1008",
	Doc:      "Non-canonical key in http.Header map",
	URL:      "https://staticcheck.dev/docs/checks/#SA1008",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

const header = "net/http.Header"

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	fn := func(node ast.Node, push bool) bool {
		if !push {
			return false
		}
		if assign, ok := node.(*ast.AssignStmt); ok {
			for _, expr := range assign.Lhs {
				op, ok := expr.(*ast.IndexExpr)
				if !ok {
					continue
				}
				if check.TypeNamed(info.TypeOf(op.X), header) {
					return false
				}
			}
			return true
		}
		op, ok := node.(*ast.IndexExpr)
		if !ok {
			return true
		}
		v := info.Types[op.Index].Value
		if check.Rejects(v == nil || v.Kind() != constant.String) {
			return true
		}
		if !check.TypeNamed(info.TypeOf(op.X), header) {
			return true
		}
		if v == nil || v.Kind() != constant.String {
			return true
		}
		s := constant.StringVal(v)
		canonical := http.CanonicalHeaderKey(s)
		if s == canonical {
			return true
		}
		var fix analysis.SuggestedFix
		switch op.Index.(type) {
		case *ast.BasicLit:
			fix = analysis.SuggestedFix{Message: "Canonicalize header key", TextEdits: []analysis.TextEdit{{Pos: op.Index.Pos(), End: op.Index.End(), NewText: []byte(strconv.Quote(canonical))}}}
		case *ast.Ident:
			call := &ast.CallExpr{
				Fun:  &ast.SelectorExpr{X: &ast.Ident{Name: "http"}, Sel: &ast.Ident{Name: "CanonicalHeaderKey"}},
				Args: []ast.Expr{op.Index},
			}
			fix = analysis.SuggestedFix{Message: "Wrap in http.CanonicalHeaderKey", TextEdits: []analysis.TextEdit{{Pos: op.Index.Pos(), End: op.Index.End(), NewText: []byte(check.Render(pass.Fset, call))}}}
		}
		msg := fmt.Sprintf("keys in http.Header are canonicalized, %q is not canonical; fix the constant or use http.CanonicalHeaderKey", s)
		if fix.Message != "" {
			r.Report(op, msg, fix)
		} else {
			r.Report(op, msg)
		}
		return true
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Nodes([]ast.Node{(*ast.AssignStmt)(nil), (*ast.IndexExpr)(nil)}, fn)
	return nil, nil
}
