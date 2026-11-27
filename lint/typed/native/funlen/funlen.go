// Package funlen is the funlen analyzer of github.com/ultraware/funlen v0.2.0, owned by vxc: it reports functions that have
// too many lines or statements, with golangci-lint's funlen settings.
package funlen

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

const (
	defaultLineLimit = 60
	defaultStmtLimit = 40
)

// Analyzer is funlen with golangci-lint's default limits.
var Analyzer = New(typedapi.FunlenSettings{})

// New returns the analyzer with golangci-lint's funlen limits; a nil or zero limit takes the default, a negative one turns
// that check off, and comments are ignored unless ignore-comments is false.
func New(s typedapi.FunlenSettings) *analysis.Analyzer {
	lineLimit := limitOr(s.Lines, defaultLineLimit)
	stmtLimit := limitOr(s.Statements, defaultStmtLimit)
	ignoreComments := s.IgnoreComments == nil || *s.IgnoreComments
	return &analysis.Analyzer{
		Name: "funlen",
		Doc:  "Checks for long functions.",
		URL:  "https://github.com/ultraware/funlen",
		Run: func(pass *analysis.Pass) (any, error) {
			run(pass, lineLimit, stmtLimit, ignoreComments)
			return nil, nil
		},
	}
}

// Configure builds the analyzer from the linters.settings.funlen entries of the configuration.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.FunlenSettings]("funlen", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func limitOr(v *int, def int) int {
	if v == nil || *v == 0 {
		return def
	}
	return *v
}

func run(pass *analysis.Pass, lineLimit, stmtLimit int, ignoreComments bool) {
	for _, file := range pass.Files {
		cmap := ast.NewCommentMap(pass.Fset, file, file.Comments)

		for _, f := range file.Decls {
			decl, ok := f.(*ast.FuncDecl)
			if !ok || decl.Body == nil {
				continue
			}

			if stmtLimit > 0 {
				if stmts := parseStmts(decl.Body.List); stmts > stmtLimit {
					pass.Reportf(decl.Name.Pos(), "Function '%s' has too many statements (%d > %d)", decl.Name.Name, stmts, stmtLimit)
					continue
				}
			}

			if lineLimit > 0 {
				if lines := getLines(pass.Fset, decl, cmap.Filter(decl), ignoreComments); lines > lineLimit {
					pass.Reportf(decl.Name.Pos(), "Function '%s' is too long (%d > %d)", decl.Name.Name, lines, lineLimit)
				}
			}
		}
	}
}

func getLines(fset *token.FileSet, f *ast.FuncDecl, cmap ast.CommentMap, ignoreComments bool) int {
	lineCount := fset.Position(f.End()).Line - fset.Position(f.Pos()).Line - 1

	if !ignoreComments {
		return lineCount
	}

	var commentCount int
	for _, c := range cmap.Comments() {
		if fset.Position(c.Pos()).Line > fset.Position(f.Pos()).Line && fset.Position(c.End()).Line < fset.Position(f.End()).Line {
			commentCount += len(c.List)
		}
	}

	return lineCount - commentCount
}

func parseStmts(s []ast.Stmt) (total int) {
	for _, v := range s {
		total++
		switch stmt := v.(type) {
		case *ast.BlockStmt:
			total += parseStmts(stmt.List) - 1
		case *ast.ForStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.RangeStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.IfStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.SwitchStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.TypeSwitchStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.SelectStmt:
			total += parseStmts(stmt.Body.List)
		case *ast.CaseClause:
			total += parseStmts(stmt.Body)
		case *ast.AssignStmt:
			total += checkInlineFunc(stmt.Rhs[0])
		case *ast.GoStmt:
			total += checkInlineFunc(stmt.Call.Fun)
		case *ast.DeferStmt:
			total += checkInlineFunc(stmt.Call.Fun)
		}
	}
	return total
}

func checkInlineFunc(stmt ast.Expr) int {
	if block, ok := stmt.(*ast.FuncLit); ok {
		return parseStmts(block.Body.List)
	}
	return 0
}
