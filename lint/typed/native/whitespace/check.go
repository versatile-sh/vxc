package whitespace

import (
	"go/ast"
	"go/token"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

func runFile(file *ast.File, fset *token.FileSet, s typedapi.WhitespaceSettings) []analysis.Diagnostic {
	var messages []analysis.Diagnostic
	for _, f := range file.Decls {
		decl, ok := f.(*ast.FuncDecl)
		if !ok || decl.Body == nil {
			continue
		}
		vis := visitor{file.Comments, fset, nil, make(map[*ast.BlockStmt]bool), s}
		ast.Walk(&vis, decl)
		messages = append(messages, vis.messages...)
	}
	return messages
}

type visitor struct {
	comments    []*ast.CommentGroup
	fset        *token.FileSet
	messages    []analysis.Diagnostic
	wantNewline map[*ast.BlockStmt]bool
	settings    typedapi.WhitespaceSettings
}

func (v *visitor) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return v
	}

	if stmt, ok := node.(*ast.IfStmt); ok && v.settings.MultiIf {
		checkMultiLine(v, stmt.Body, stmt.Cond)
	}

	if stmt, ok := node.(*ast.FuncLit); ok && v.settings.MultiFunc {
		checkMultiLine(v, stmt.Body, stmt.Type)
	}

	if stmt, ok := node.(*ast.FuncDecl); ok && v.settings.MultiFunc {
		checkMultiLine(v, stmt.Body, stmt.Type)
	}

	if stmt, ok := node.(*ast.BlockStmt); ok {
		wantNewline := v.wantNewline[stmt]

		comments := v.comments
		if wantNewline {
			comments = nil
		}

		opening, first, last := firstAndLast(comments, v.fset, stmt)
		startMsg := checkStart(v.fset, opening, first)

		if wantNewline && startMsg == nil && len(stmt.List) >= 1 {
			v.messages = append(v.messages, analysis.Diagnostic{
				Pos:     opening,
				Message: "multi-line statement should be followed by a newline",
				SuggestedFixes: []analysis.SuggestedFix{{
					TextEdits: []analysis.TextEdit{{
						Pos:     stmt.List[0].Pos(),
						End:     stmt.List[0].Pos(),
						NewText: []byte("\n"),
					}},
				}},
			})
		} else if !wantNewline && startMsg != nil {
			v.messages = append(v.messages, *startMsg)
		}

		if msg := checkEnd(v.fset, stmt.Rbrace, last); msg != nil {
			v.messages = append(v.messages, *msg)
		}
	}

	return v
}

func checkMultiLine(v *visitor, body *ast.BlockStmt, stmtStart ast.Node) {
	start, end := posLine(v.fset, stmtStart.Pos()), posLine(v.fset, stmtStart.End())
	if end > start {
		v.wantNewline[body] = true
	}
}

func posLine(fset *token.FileSet, pos token.Pos) int {
	return fset.Position(pos).Line
}

func firstAndLast(comments []*ast.CommentGroup, fset *token.FileSet, stmt *ast.BlockStmt) (token.Pos, ast.Node, ast.Node) {
	openingPos := stmt.Lbrace + 1

	if len(stmt.List) == 0 {
		return openingPos, nil, nil
	}

	first, last := ast.Node(stmt.List[0]), ast.Node(stmt.List[len(stmt.List)-1])

	for _, c := range comments {
		if posLine(fset, c.Pos()) == posLine(fset, openingPos) && c.Pos() > openingPos {
			if posLine(fset, c.End()) != posLine(fset, openingPos) {
				first = c
			} else {
				openingPos = c.End()
			}
		}

		if posLine(fset, c.Pos()) == posLine(fset, stmt.Pos()) || posLine(fset, c.End()) == posLine(fset, stmt.End()) {
			continue
		}

		if c.Pos() < stmt.Pos() || c.End() > stmt.End() {
			continue
		}

		if c.Pos() < first.Pos() {
			first = c
		}

		if c.End() > last.End() {
			last = c
		}
	}

	return openingPos, first, last
}

func checkStart(fset *token.FileSet, start token.Pos, first ast.Node) *analysis.Diagnostic {
	if first == nil {
		return nil
	}

	if posLine(fset, start)+1 < posLine(fset, first.Pos()) {
		return &analysis.Diagnostic{
			Pos:     start,
			Message: "unnecessary leading newline",
			SuggestedFixes: []analysis.SuggestedFix{{
				TextEdits: []analysis.TextEdit{{
					Pos:     start,
					End:     first.Pos(),
					NewText: []byte("\n"),
				}},
			}},
		}
	}

	return nil
}

func checkEnd(fset *token.FileSet, end token.Pos, last ast.Node) *analysis.Diagnostic {
	if last == nil {
		return nil
	}

	if posLine(fset, end)-1 > posLine(fset, last.End()) {
		return &analysis.Diagnostic{
			Pos:     end,
			Message: "unnecessary trailing newline",
			SuggestedFixes: []analysis.SuggestedFix{{
				TextEdits: []analysis.TextEdit{{
					Pos:     last.End(),
					End:     end,
					NewText: []byte("\n"),
				}},
			}},
		}
	}

	return nil
}
