package exhaustive

import (
	"go/ast"
	"go/token"
	"sort"

	"golang.org/x/tools/go/ast/inspector"
)

func switchComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	return nodeComments(c, fset, groups)
}

func compositeLitComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	var ret []*ast.CommentGroup
	seen := make(map[*ast.CommentGroup]struct{})
	add := func(gs ...*ast.CommentGroup) {
		for _, g := range gs {
			if _, ok := seen[g]; ok {
				continue
			}
			seen[g] = struct{}{}
			ret = append(ret, g)
		}
	}

loop:
	for c := range c.Enclosing((*ast.AssignStmt)(nil), (*ast.ValueSpec)(nil), (*ast.GenDecl)(nil)) {
		switch n := c.Node().(type) {
		case *ast.AssignStmt:
			add(nodeComments(c, fset, groups)...)
			break loop
		case *ast.ValueSpec:
			add(n.Doc)
			add(n.Comment)
			add(nodeComments(c, fset, groups)...)
		case *ast.GenDecl:
			add(n.Doc)
			add(nodeComments(c, fset, groups)...)
			break loop
		}
	}

	return ret
}

func nodeComments(c inspector.Cursor, fset *token.FileSet, groups []*ast.CommentGroup) []*ast.CommentGroup {
	var afterLine int
	if v, ok := c.PrevSibling(); ok {
		afterLine = fset.Position(v.Node().End()).Line
	} else {
		afterLine = fset.Position(c.Parent().Node().Pos()).Line
	}

	idx := sort.Search(len(groups), func(i int) bool {
		return fset.Position(groups[i].Pos()).Line > afterLine
	})
	groups = groups[idx:]

	idx = sort.Search(len(groups), func(i int) bool {
		return groups[i].End() > c.Node().Pos()
	})
	groups = groups[:idx]

	cLine := fset.Position(c.Node().Pos()).Line
	idx = sort.Search(len(groups), func(i int) bool {
		return fset.Position(groups[i].End()).Line >= cLine-1
	})
	groups = groups[idx:]

	return groups
}
