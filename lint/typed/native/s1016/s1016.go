// Package s1016 is staticcheck's S1016: a struct literal that copies every field of another struct value, which a type
// conversion says in one step.
package s1016

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports T{A: v.A, B: v.B} when v's type is another named struct type of the same package with identical
// fields, outside generated files, with the fix that converts v.
var Analyzer = &analysis.Analyzer{
	Name:     "S1016",
	Doc:      "Use a type conversion instead of manually copying struct fields",
	URL:      "https://staticcheck.dev/docs/checks/#S1016",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	addressed := map[*ast.CompositeLit]bool{}
	fn := func(node ast.Node) {
		lit := node.(*ast.CompositeLit)
		if addressed[lit] {
			return
		}
		if check.Rejects(len(lit.Elts) == 0) {
			return
		}
		var typ1 types.Type
		var named1 *types.Named
		switch typ := info.TypeOf(lit.Type).(type) {
		case *types.Named:
			typ1 = typ
			named1 = typ
		case *types.Alias:
			if n, ok := types.Unalias(typ).(*types.Named); ok {
				typ1 = typ
				named1 = n
			}
		}
		if typ1 == nil {
			return
		}
		s1, ok := typ1.Underlying().(*types.Struct)
		if !ok {
			return
		}
		var typ2 types.Type
		var named2 *types.Named
		var ident *ast.Ident
		getSelType := func(expr ast.Expr) (types.Type, *ast.Ident, bool) {
			sel, ok := expr.(*ast.SelectorExpr)
			if !ok {
				return nil, nil, false
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return nil, nil, false
			}
			typ := info.TypeOf(sel.X)
			return typ, ident, typ != nil
		}
		if len(lit.Elts) == 0 || s1.NumFields() != len(lit.Elts) {
			return
		}
		for i, elt := range lit.Elts {
			var t types.Type
			var id *ast.Ident
			var ok bool
			switch elt := elt.(type) {
			case *ast.SelectorExpr:
				t, id, ok = getSelType(elt)
				if !ok {
					return
				}
				if i >= s1.NumFields() || s1.Field(i).Name() != elt.Sel.Name {
					return
				}
			case *ast.KeyValueExpr:
				var sel *ast.SelectorExpr
				sel, ok = elt.Value.(*ast.SelectorExpr)
				if !ok {
					return
				}
				if elt.Key.(*ast.Ident).Name != sel.Sel.Name {
					return
				}
				t, id, ok = getSelType(elt.Value)
			}
			if !ok {
				return
			}
			if ident != nil && info.ObjectOf(ident) != info.ObjectOf(id) {
				return
			}
			switch t := t.(type) {
			case *types.Named:
				typ2 = t
				named2 = t
			case *types.Alias:
				if n, ok := types.Unalias(t).(*types.Named); ok {
					typ2 = t
					named2 = n
				}
			}
			if typ2 == nil {
				return
			}
			ident = id
		}
		if typ2 == nil {
			return
		}
		if named1.Obj().Pkg() != named2.Obj().Pkg() {
			return
		}
		s2, ok := typ2.Underlying().(*types.Struct)
		if !ok {
			return
		}
		if typ1 == typ2 {
			return
		}
		if version.Compare(check.LanguageVersion(pass, node.Pos()), "go1.8") >= 0 {
			if !types.IdenticalIgnoreTags(s1, s2) {
				return
			}
		} else if !types.Identical(s1, s2) {
			return
		}
		conversion := &ast.CallExpr{Fun: lit.Type, Args: []ast.Expr{ident}}
		r.ReportHandwritten(node,
			fmt.Sprintf("should convert %s (type %s) to %s instead of using struct literal", ident.Name, types.TypeString(typ2, types.RelativeTo(pass.Pkg)), types.TypeString(typ1, types.RelativeTo(pass.Pkg))),
			analysis.SuggestedFix{Message: "Use type conversion", TextEdits: []analysis.TextEdit{{Pos: node.Pos(), End: node.End(), NewText: []byte(check.Render(pass.Fset, conversion))}}})
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.UnaryExpr)(nil), (*ast.CompositeLit)(nil)}, func(n ast.Node) {
		if unary, ok := n.(*ast.UnaryExpr); ok {
			if lit, ok := unary.X.(*ast.CompositeLit); ok && unary.Op == token.AND {
				addressed[lit] = true
			}
			return
		}
		fn(n)
	})
	return nil, nil
}
