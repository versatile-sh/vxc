// Package qf1011 is staticcheck's QF1011: a local variable declaration whose type the right-hand side already gives.
package qf1011

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the type of a var declaration inside a function when every value has that type, and an untyped
// value would get it by default, outside generated files, with the fix that deletes the type.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1011",
	Doc:      "Omit redundant type from variable declaration",
	URL:      "https://staticcheck.dev/docs/checks/#QF1011",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func topLevel(f *ast.File, decl *ast.GenDecl) bool {
	i := sort.Search(len(f.Decls), func(i int) bool { return f.Decls[i].End() > decl.Pos() })
	return i < len(f.Decls) && f.Decls[i] == ast.Decl(decl)
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	eval := func(expr ast.Expr) types.TypeAndValue {
		local := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		if err := types.CheckExpr(pass.Fset, pass.Pkg, expr.Pos(), expr, local); err != nil {
			panic(err)
		}
		return local.Types[expr]
	}
	var file *ast.File
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.File)(nil), (*ast.GenDecl)(nil)}, func(n ast.Node) {
		if f, ok := n.(*ast.File); ok {
			file = f
			return
		}
		decl := n.(*ast.GenDecl)
		if decl.Tok != token.VAR || topLevel(file, decl) {
			return
		}
		asked := false
	specs:
		for _, spec := range decl.Specs {
			spec := spec.(*ast.ValueSpec)
			if spec.Type == nil || len(spec.Names) != len(spec.Values) {
				continue
			}
			lhs := info.TypeOf(spec.Type)
			for _, v := range spec.Values {
				if !types.Identical(lhs, info.TypeOf(v)) {
					continue specs
				}
				if !asked {
					asked = true
					if by, _ := r.Generator(decl.Pos()); by == "by cmd/cgo;" {
						return
					}
				}
				tv := eval(v)
				if b, ok := types.Unalias(tv.Type).(*types.Basic); ok && b.Info()&types.IsUntyped != 0 && lhs != types.Default(b) {
					continue specs
				}
			}
			r.ReportHandwritten(spec.Type, fmt.Sprintf("could omit type %s from declaration; it will be inferred from the right-hand side", check.Render(pass.Fset, spec.Type)),
				analysis.SuggestedFix{Message: "Remove redundant type", TextEdits: []analysis.TextEdit{{Pos: spec.Type.Pos(), End: spec.Type.End()}}})
		}
	})
	return nil, nil
}
