// Package sa9003 is staticcheck's SA9003: an empty body in an if or else branch.
package sa9003

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside generated files, an if statement or else block with an empty body, except in example
// functions of test files.
var Analyzer = &analysis.Analyzer{
	Name: "SA9003",
	Doc:  "Empty body in an if or else branch",
	URL:  "https://staticcheck.dev/docs/checks/#SA9003",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	cb := func(node ast.Node) bool {
		ifstmt, ok := node.(*ast.IfStmt)
		if !ok {
			return true
		}
		if ifstmt.Else != nil {
			b, ok := ifstmt.Else.(*ast.BlockStmt)
			if !ok || len(b.List) != 0 {
				return true
			}
			if !r.Generated(b.Pos()) {
				pass.Report(analysis.Diagnostic{Pos: b.Pos(), End: b.End(), Message: "empty branch"})
			}
		}
		if len(ifstmt.Body.List) != 0 || r.Generated(ifstmt.Pos()) {
			return true
		}
		pass.Report(analysis.Diagnostic{Pos: ifstmt.Pos(), End: ifstmt.Cond.End(), Message: "empty branch"})
		return true
	}
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body != nil && !isExample(pass, n.Name.Name, n.Pos()) {
					ast.Inspect(n, cb)
				}
			case *ast.FuncLit:
				if !inExample(pass, f, n) {
					ast.Inspect(n, cb)
				}
			case *ast.RangeStmt:
				if _, ok := typeutil.CoreType(pass.TypesInfo.TypeOf(n.X)).(*types.Signature); ok {
					ast.Inspect(n, cb)
				}
			}
			return true
		})
	}
	return nil, nil
}

func isExample(pass *analysis.Pass, name string, pos token.Pos) bool {
	return strings.HasPrefix(name, "Example") && check.InTest(pass, pos)
}

func inExample(pass *analysis.Pass, f *ast.File, lit *ast.FuncLit) bool {
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if ok && fn.Body != nil && isExample(pass, fn.Name.Name, fn.Pos()) && fn.Pos() <= lit.Pos() && lit.End() <= fn.End() {
			return true
		}
	}
	return false
}
