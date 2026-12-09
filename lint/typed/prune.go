package typed

import (
	"go/ast"
	"go/types"
	"slices"
	"strings"
	"sync"

	"golang.org/x/tools/go/analysis"
)

type factSource func(syntax []*ast.File, info *types.Info) bool

var factSources = sync.OnceValue(func() map[string]factSource {
	return map[string]factSource{
		"printf": declaresAnyVariadic,
		"inline": hasFixDirective,
	}
})

func declaresAnyVariadic(syntax []*ast.File, info *types.Info) bool {
	found := false
	for _, f := range syntax {
		ast.Inspect(f, func(x ast.Node) bool {
			if e, ok := x.(*ast.Ellipsis); ok && e.Elt != nil {
				t := info.TypeOf(e.Elt)
				if t == nil {
					found = true
				} else if i, ok := types.Unalias(t).(*types.Interface); ok && i.Empty() {
					found = true
				}
			}
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

func hasFixDirective(syntax []*ast.File, _ *types.Info) bool {
	fix := func(cg *ast.CommentGroup) bool {
		if cg == nil {
			return false
		}
		for _, c := range cg.List {
			if strings.Contains(c.Text, "go:fix") {
				return true
			}
		}
		return false
	}
	for _, f := range syntax {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if fix(d.Doc) {
					return true
				}
			case *ast.GenDecl:
				if fix(d.Doc) {
					return true
				}
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						if fix(s.Doc) {
							return true
						}
					case *ast.ValueSpec:
						if fix(s.Doc) {
							return true
						}
					}
				}
			}
		}
	}
	return false
}

func (n *node) pruneRun(syntax []*ast.File, info *types.Info) []*analysis.Analyzer {
	var dropped map[*analysis.Analyzer]bool
	for _, a := range n.run {
		src, ok := factSources()[a.Name]
		if !ok || len(a.FactTypes) == 0 || n.reports[a] || src(syntax, info) {
			continue
		}
		if dropped == nil {
			dropped = map[*analysis.Analyzer]bool{}
		}
		dropped[a] = true
	}
	if dropped == nil {
		return n.run
	}
	need := make(map[*analysis.Analyzer]bool, len(n.run))
	var mark func(*analysis.Analyzer)
	mark = func(a *analysis.Analyzer) {
		if need[a] {
			return
		}
		need[a] = true
		for _, r := range a.Requires {
			mark(r)
		}
	}
	for _, a := range n.run {
		if !dropped[a] && (n.reports[a] || len(a.FactTypes) > 0) {
			mark(a)
		}
	}
	return slices.DeleteFunc(slices.Clone(n.run), func(a *analysis.Analyzer) bool { return !need[a] })
}
