// Package sa9004 is staticcheck's SA9004: a group of constants in which only the first has an explicit type.
package sa9004

import (
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports the first constant of a run of adjacent constants given literal values when only it has a type,
// with the fix that gives the type to every constant of the run.
var Analyzer = rule.Typed{
	Name:     "SA9004",
	Doc:      "Only the first constant has an explicit type",
	URL:      "https://staticcheck.dev/docs/checks/#SA9004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func groupSpecs(fset *token.FileSet, specs []ast.Spec) [][]ast.Spec {
	if len(specs) == 0 {
		return nil
	}
	groups := make([][]ast.Spec, 1)
	groups[0] = append(groups[0], specs[0])
	for _, spec := range specs[1:] {
		g := groups[len(groups)-1]
		if fset.PositionFor(spec.Pos(), false).Line-1 != fset.PositionFor(g[len(g)-1].End(), false).Line {
			groups = append(groups, nil)
		}
		groups[len(groups)-1] = append(groups[len(groups)-1], spec)
	}
	return groups
}

func uniform(info *types.Info, group []ast.Spec) bool {
	if group[0].(*ast.ValueSpec).Type == nil {
		return false
	}
	firstType := info.TypeOf(group[0].(*ast.ValueSpec).Values[0])
	for i, spec := range group {
		spec := spec.(*ast.ValueSpec)
		if i > 0 && spec.Type != nil {
			return false
		}
		if len(spec.Names) != 1 || len(spec.Values) != 1 {
			return false
		}
		if !types.ConvertibleTo(info.TypeOf(spec.Values[0]), firstType) {
			return false
		}
		switch v := spec.Values[0].(type) {
		case *ast.BasicLit:
		case *ast.UnaryExpr:
			if _, ok := v.X.(*ast.BasicLit); !ok {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.GenDecl)(nil)}, func(n ast.Node) {
		decl := n.(*ast.GenDecl)
		if !decl.Lparen.IsValid() || decl.Tok != token.CONST {
			return
		}
		for _, group := range groupSpecs(pass.Fset, decl.Specs) {
			if len(group) < 2 || !uniform(pass.TypesInfo, group) {
				continue
			}
			var edits []rule.TextEdit
			typ := group[0].(*ast.ValueSpec).Type
			for _, spec := range group[1:] {
				nspec := *spec.(*ast.ValueSpec)
				nspec.Type = typ
				nspec.Comment = nil
				edits = append(edits, rule.TextEdit{Pos: spec.Pos(), End: spec.End(), NewText: []byte(check.Render(pass.Fset, &nspec))})
			}
			pass.Report(rule.Diagnostic{
				Pos: group[0].Pos(), End: group[0].End(),
				Message:        "only the first constant in this group has an explicit type",
				SuggestedFixes: []rule.SuggestedFix{{Message: "Add type to all constants in group", TextEdits: edits}},
			})
		}
	})
	return nil
}
