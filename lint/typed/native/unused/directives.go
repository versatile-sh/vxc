package unused

import (
	"go/ast"
	"go/token"
	"strings"
)

type directive struct {
	command   string
	arguments []string
	node      ast.Node
}

func directives(fset *token.FileSet, files []*ast.File) []directive {
	var dirs []directive
	for _, f := range files {
		if !hasDirective(f) {
			continue
		}
		for n, cgs := range ast.NewCommentMap(fset, f, f.Comments) {
			for _, cg := range cgs {
				for _, c := range cg.List {
					if !strings.HasPrefix(c.Text, "//lint:") {
						continue
					}
					fields := strings.Split(strings.TrimPrefix(c.Text, "//lint:"), " ")
					dirs = append(dirs, directive{command: fields[0], arguments: fields[1:], node: n})
				}
			}
		}
	}
	return dirs
}

func hasDirective(f *ast.File) bool {
	for _, cg := range f.Comments {
		for _, c := range cg.List {
			if strings.HasPrefix(c.Text, "//lint:") {
				return true
			}
		}
	}
	return false
}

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
