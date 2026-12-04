// Code generated from github.com/gostaticanalysis/comment@v1.5.0/comment.go; DO NOT EDIT.

package comment

import (
	"go/ast"
	"go/token"
	"strings"
)

type Maps []ast.CommentMap

func New(fset *token.FileSet, files []*ast.File) Maps {
	maps := make(Maps, len(files))
	for i := range files {
		maps[i] = ast.NewCommentMap(fset, files[i], files[i].Comments)
	}
	return maps
}

func (maps Maps) Comments(n ast.Node) []*ast.CommentGroup {
	for i := range maps {
		if maps[i][n] != nil {
			return maps[i][n]
		}
	}
	return nil
}

func (maps Maps) CommentsByPos(pos token.Pos) []*ast.CommentGroup {
	for i := range maps {
		for n, cgs := range maps[i] {
			if n.Pos() == pos {
				return cgs
			}
		}
	}
	return nil
}

func (maps Maps) Annotated(n ast.Node, annotation string) bool {
	for _, cg := range maps.Comments(n) {
		if strings.HasPrefix(strings.TrimSpace(cg.Text()), annotation) {
			return true
		}
	}
	return false
}

func (maps Maps) Ignore(n ast.Node, check string) bool {
	for _, cg := range maps.Comments(n) {
		if hasIgnoreCheck(cg, check) {
			return true
		}
	}
	return false
}

func (maps Maps) IgnorePos(pos token.Pos, check string) bool {
	for _, cg := range maps.CommentsByPos(pos) {
		if hasIgnoreCheck(cg, check) {
			return true
		}
	}
	return false
}

func (maps Maps) CommentsByLine(fset *token.FileSet, line int) []*ast.CommentGroup {
	for i := range maps {
		for n, cgs := range maps[i] {
			l := fset.File(n.Pos()).Line(n.Pos())
			if l == line {
				return cgs
			}
		}
	}
	return nil
}

func (maps Maps) CommentsByPosLine(fset *token.FileSet, pos token.Pos) []*ast.CommentGroup {
	f1 := fset.File(pos)
	for i := range maps {
		for n, cgs := range maps[i] {
			f2 := fset.File(n.Pos())
			if f1 != f2 {

				continue
			}

			if f1.Line(pos) == f2.Line(n.Pos()) {
				return cgs
			}
		}
	}
	return nil
}

func (maps Maps) IgnoreLine(fset *token.FileSet, line int, check string) bool {
	for _, cg := range maps.CommentsByLine(fset, line) {
		if hasIgnoreCheck(cg, check) {
			return true
		}
	}
	return false
}

func (maps Maps) IgnorePosLine(fset *token.FileSet, pos token.Pos, check string) bool {
	for _, cg := range maps.CommentsByPosLine(fset, pos) {
		if hasIgnoreCheck(cg, check) {
			return true
		}
	}
	return false
}

func hasIgnoreCheck(cg *ast.CommentGroup, check string) bool {
	for _, list := range cg.List {
		if !strings.HasPrefix(list.Text, "//") {
			continue
		}

		s := strings.TrimSpace(list.Text[2:])
		txt := strings.Split(s, " ")
		if len(txt) < 3 || txt[0] != "lint:ignore" {
			continue
		}

		checks := strings.Split(txt[1], ",")
		for i := range checks {
			if check == checks[i] {
				return true
			}
		}
	}

	return false
}
