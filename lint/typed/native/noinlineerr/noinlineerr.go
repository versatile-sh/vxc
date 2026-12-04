// Package noinlineerr is the noinlineerr linter of github.com/AlwxSin/noinlineerr v1.0.6, owned by vxc: comments
// stripped, imports on vxc's copies.
package noinlineerr

import (
	"bytes"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

func errMessage(tok token.Token) string {
	if tok == token.ASSIGN {
		return "avoid inline error handling using `if err = ...; err != nil`; use plain assignment `err = ...`"
	}

	return "avoid inline error handling using `if err := ...; err != nil`; use plain assignment `err := ...`"
}

// NewAnalyzer is kept from the upstream noinlineerr.
func NewAnalyzer() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "noinlineerr",
		Doc:      "Disallows inline error handling (`if err := ...; err != nil {`)",
		Run:      run,
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
}

func run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, nil
	}

	nodeFilter := []ast.Node{
		(*ast.IfStmt)(nil),
	}

	insp.Preorder(nodeFilter, inlineErrorInspector(pass))

	return nil, nil
}

func inlineErrorInspector(pass *analysis.Pass) func(n ast.Node) {
	return func(n ast.Node) {
		ifStmt, ok := n.(*ast.IfStmt)
		if !ok || ifStmt.Init == nil {
			return
		}

		assignStmt, ok := ifStmt.Init.(*ast.AssignStmt)
		if !ok {
			return
		}

		for _, lhs := range assignStmt.Lhs {
			ident, ok := lhs.(*ast.Ident)
			if !ok {
				continue
			}

			obj := pass.TypesInfo.ObjectOf(ident)
			if !isError(obj) || ident.Name == "_" || !errorUsedInCondition(ifStmt.Cond, ident.Name) {
				continue
			}

			if len(assignStmt.Lhs) != 1 || (assignStmt.Tok == token.DEFINE && shadowVarsExists(ident.Name, pass.TypesInfo.Scopes[ifStmt])) {
				pass.Reportf(ident.Pos(), "%s", errMessage(assignStmt.Tok))
				return
			}

			var buf bytes.Buffer

			if err := printer.Fprint(&buf, pass.Fset, assignStmt); err != nil {
				pass.Reportf(ident.Pos(), "%s", errMessage(assignStmt.Tok))
				return
			}

			assignText := buf.String()

			pass.Report(analysis.Diagnostic{
				Pos:     ident.Pos(),
				End:     ident.End(),
				Message: errMessage(assignStmt.Tok),
				SuggestedFixes: []analysis.SuggestedFix{
					{
						Message: "move err assignment outside if",
						TextEdits: []analysis.TextEdit{
							{

								Pos:     ifStmt.Pos(),
								End:     ifStmt.Pos(),
								NewText: []byte(assignText + "\n"),
							},
							{

								Pos:     assignStmt.Pos(),
								End:     assignStmt.End() + 1,
								NewText: nil,
							},
						},
					},
				},
			})
		}
	}
}

func isError(obj types.Object) bool {
	if obj == nil {
		return false
	}

	errorType := types.Universe.Lookup("error").Type()

	return types.AssignableTo(obj.Type(), errorType)
}

func shadowVarsExists(name string, scope *types.Scope) bool {
	if scope == nil {
		return false
	}

	parentScope := scope.Parent()
	if parentScope == nil {
		return false
	}

	return parentScope.Lookup(name) != nil
}

func errorUsedInCondition(cond ast.Expr, errIdentName string) bool {
	used := false

	ast.Inspect(cond, func(n ast.Node) bool {
		ident, ok := n.(*ast.Ident)
		if !ok {
			return true
		}

		if ident.Name == errIdentName {
			used = true
			return false
		}

		return true
	})

	return used
}
