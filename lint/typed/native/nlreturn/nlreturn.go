// Package nlreturn is the nlreturn analyzer of github.com/ssgreg/nlreturn v2.2.1, owned by vxc: it reports a return or
// branch statement with no blank line before it, with golangci-lint's block-size setting (unset is 0).
package nlreturn

import (
	"fmt"
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const doc = `Linter requires a new line before return and branch statements except when the return is alone inside a statement group (such as an if statement) to increase code clarity.`

// Analyzer is nlreturn with golangci-lint's default settings.
var Analyzer = New(typedapi.NlreturnSettings{})

// New returns the analyzer that reports a return or branch without a blank line before it, unless it sits within blockSize lines of its block start.
func New(s typedapi.NlreturnSettings) *analysis.Analyzer {
	blockSize := int(s.BlockSize)
	return &analysis.Analyzer{
		Name: "nlreturn",
		Doc:  doc,
		Run: func(pass *analysis.Pass) (any, error) {
			for _, f := range pass.Files {
				ast.Inspect(f, func(node ast.Node) bool {
					switch c := node.(type) {
					case *ast.CaseClause:
						inspectBlock(pass, blockSize, c.Body)
					case *ast.CommClause:
						inspectBlock(pass, blockSize, c.Body)
					case *ast.BlockStmt:
						inspectBlock(pass, blockSize, c.List)
					}
					return true
				})
			}
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.nlreturn entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.NlreturnSettings]("nlreturn", m)
	if err != nil {
		return nil, fmt.Errorf("nlreturn settings: %w", err)
	}
	return New(s), nil
}

func inspectBlock(pass *analysis.Pass, blockSize int, block []ast.Stmt) {
	for i, stmt := range block {
		switch stmt.(type) {
		case *ast.BranchStmt, *ast.ReturnStmt:
			if i == 0 || line(pass, stmt.Pos())-line(pass, block[0].Pos()) < blockSize {
				return
			}
			if line(pass, stmt.Pos())-line(pass, block[i-1].End()) <= 1 {
				pass.Report(analysis.Diagnostic{
					Pos:     stmt.Pos(),
					Message: fmt.Sprintf("%s with no blank line before", name(stmt)),
					SuggestedFixes: []analysis.SuggestedFix{{
						TextEdits: []analysis.TextEdit{{Pos: stmt.Pos(), NewText: []byte("\n"), End: stmt.Pos()}},
					}},
				})
			}
		}
	}
}

func name(stmt ast.Stmt) string {
	switch c := stmt.(type) {
	case *ast.BranchStmt:
		return c.Tok.String()
	case *ast.ReturnStmt:
		return "return"
	default:
		return "unknown"
	}
}

func line(pass *analysis.Pass, pos token.Pos) int {
	return pass.Fset.Position(pos).Line
}
