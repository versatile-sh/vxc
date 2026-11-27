// Package s1021 is staticcheck's S1021: a variable declared without a value and assigned on the next line.
package s1021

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

// Analyzer reports var x T followed by x = v when v does not refer to x and the block assigns x only once, outside
// generated files, with the fix that merges the two.
var Analyzer = rule.Typed{
	Name:     "S1021",
	Doc:      "Merge variable declaration and assignment",
	URL:      "https://staticcheck.dev/docs/checks/#S1021",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

func refersTo(info *types.Info, expr ast.Expr, obj types.Object) bool {
	found := false
	ast.Inspect(expr, func(node ast.Node) bool {
		id, ok := node.(*ast.Ident)
		if !ok {
			return true
		}
		if obj == info.ObjectOf(id) {
			found = true
			return false
		}
		return true
	})
	return found
}

func assignedTwice(info *types.Info, root ast.Node, obj types.Object) bool {
	num := 0
	ast.Inspect(root, func(node ast.Node) bool {
		if num >= 2 {
			return false
		}
		assign, ok := node.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, lhs := range assign.Lhs {
			if id, ok := lhs.(*ast.Ident); ok && info.ObjectOf(id) == obj {
				num++
			}
		}
		return true
	})
	return num >= 2
}

func declared(stmt ast.Stmt) (*ast.DeclStmt, *ast.GenDecl, *ast.ValueSpec) {
	decl, ok := stmt.(*ast.DeclStmt)
	if !ok {
		return nil, nil, nil
	}
	gdecl, ok := decl.Decl.(*ast.GenDecl)
	if !ok || gdecl.Tok != token.VAR || len(gdecl.Specs) != 1 {
		return nil, nil, nil
	}
	vspec, ok := gdecl.Specs[0].(*ast.ValueSpec)
	if !ok || len(vspec.Names) != 1 || len(vspec.Values) != 0 {
		return nil, nil, nil
	}
	return decl, gdecl, vspec
}

func run(pass *rule.Pass) error {
	info := pass.TypesInfo
	r := check.NewReporter(pass.Analysis())
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.BlockStmt)(nil)}, func(n ast.Node) {
		block := n.(*ast.BlockStmt)
		if len(block.List) < 2 {
			return
		}
		for i, stmt := range block.List[:len(block.List)-1] {
			decl, gdecl, vspec := declared(stmt)
			if decl == nil {
				continue
			}
			assign, ok := block.List[i+1].(*ast.AssignStmt)
			if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
				continue
			}
			id, ok := assign.Lhs[0].(*ast.Ident)
			if !ok {
				continue
			}
			obj := info.ObjectOf(id)
			if info.ObjectOf(vspec.Names[0]) != obj || refersTo(info, assign.Rhs[0], obj) || assignedTwice(info, block, obj) {
				continue
			}
			merged := &ast.GenDecl{
				Specs: []ast.Spec{&ast.ValueSpec{Names: vspec.Names, Values: []ast.Expr{assign.Rhs[0]}, Type: vspec.Type}},
				Tok:   gdecl.Tok,
			}
			r.ReportHandwritten(decl, "should merge variable declaration with assignment on next line",
				analysis.SuggestedFix{Message: "Merge declaration with assignment", TextEdits: []analysis.TextEdit{{Pos: decl.Pos(), End: assign.End(), NewText: []byte(check.Render(pass.Fset, merged))}}})
		}
	})
	return nil
}
