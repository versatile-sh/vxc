package goimports

import (
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/semantic"
)

// StoreClean reports whether goimports leaves f, a gofmt-clean file of the node store resolved in info, as it is; ok is
// false for a file that needs its siblings or the module graph, or that it cannot judge.
func StoreClean(f *vx.File, info *semantic.Info, localPrefix string, formatOnly bool) (clean, ok bool) {
	if f.Aborted || info.TooDeep || !formatOnly && !refsMatchImports(f, info) {
		return false, false
	}
	return storeLayoutClean(f, localPrefix), true
}

func refsMatchImports(f *vx.File, info *semantic.Info) bool {
	if hasEmbedComment(f) {
		return false
	}
	have := make(map[string]bool, len(f.Imports))
	used := make(map[string]bool, len(f.Imports))
	for _, id := range f.Imports {
		is := f.ImportSpec(id)
		path := string(f.TokText(f.Tok[is.Path()]))
		name := ""
		if is.Name() != 0 {
			name = string(f.Name(f.Ident(is.Name()).NameID()))
		}
		if path == `"C"` || name == "_" || name == "." {
			continue
		}
		if name == "" {
			name = ImportPathToAssumedName(strings.Trim(path, `"`))
		}
		have[name] = true
	}
	covered := true
	f.Each(vx.KindSelectorExpr, func(id vx.NodeID) {
		if !covered {
			return
		}
		s := f.SelectorExpr(id)
		x := s.X()
		if f.Kind[x] != vx.KindIdent || info.Obj[x] > 0 {
			return
		}
		sel := f.Name(f.Ident(s.Sel()).NameID())
		if r, _ := utf8.DecodeRune(sel); !unicode.IsUpper(r) {
			return
		}
		name := string(f.Name(f.Ident(x).NameID()))
		if !have[name] {
			covered = false
			return
		}
		used[name] = true
	})
	if !covered {
		return false
	}
	for name := range have {
		if !used[name] {
			return false
		}
	}
	return true
}

func hasEmbedComment(f *vx.File) bool {
	for _, t := range f.Comments {
		if rest, ok := strings.CutPrefix(string(f.TokText(t)), "//go:embed"); ok && len(rest) > 0 && (rest[0] == ' ' || rest[0] == '\t') {
			return true
		}
	}
	return false
}

func lineOfOffset(f *vx.File, off uint32) int {
	i, found := slices.BinarySearch(f.Lines, off)
	if found {
		return i
	}
	return i - 1
}

func commentWithin(f *vx.File, lo, hi uint32) bool {
	i, _ := slices.BinarySearchFunc(f.Comments, lo, func(t uint32, off uint32) int {
		if f.TokOff[t] <= off {
			return -1
		}
		return 1
	})
	return i < len(f.Comments) && f.TokEnd[f.Comments[i]] < hi
}

func storeLayoutClean(f *vx.File, localPrefix string) bool {
	decls := 0
	root := f.Root(1).Decls()
	for _, d := range root {
		if f.Kind[d] != vx.KindGenDecl || f.TokKind[f.Tok[d]].Token().String() != "import" {
			continue
		}
		g := f.GenDecl(d)
		specs := g.Specs()
		if len(specs) == 0 {
			return false
		}
		hasC := false
		for _, s := range specs {
			if p, err := strconv.Unquote(string(f.TokText(f.Tok[f.ImportSpec(s).Path()]))); err == nil && p == "C" {
				hasC = true
			}
		}
		if !hasC {
			decls++
		}
		if g.Lparen() == vx.NoTok {
			continue
		}
		if !storeRunsClean(f, g, specs, localPrefix) {
			return false
		}
	}
	return decls <= 1 || len(root) <= 1
}

func specNameStart(f *vx.File, is vx.ImportSpec) uint32 {
	if is.Name() != 0 {
		return f.IdentOffset(is.Name())
	}
	return f.TokOff[f.Tok[is.Path()]]
}

func storeRunsClean(f *vx.File, g vx.GenDecl, specs []vx.NodeID, localPrefix string) bool {
	if commentWithin(f, f.TokOff[g.Lparen()], f.TokOff[g.Rparen()]) {
		return false
	}
	last := f.ImportSpec(specs[len(specs)-1])
	if lineOfOffset(f, f.TokOff[g.Rparen()]) > lineOfOffset(f, f.TokEnd[f.Tok[last.Path()]])+1 {
		return false
	}
	for j := 1; j < len(specs); j++ {
		prev, cur := f.ImportSpec(specs[j-1]), f.ImportSpec(specs[j])
		curLine, prevEnd := lineOfOffset(f, specNameStart(f, cur)), lineOfOffset(f, f.TokEnd[f.Tok[prev.Path()]])
		if curLine > 1+prevEnd {
			continue
		}
		if curLine != 1+prevEnd || !storeSpecLess(f, localPrefix, prev, cur) {
			return false
		}
	}
	return true
}

func storeSpecLess(f *vx.File, localPrefix string, a, b vx.ImportSpec) bool {
	ap, _ := strconv.Unquote(string(f.TokText(f.Tok[a.Path()])))
	bp, _ := strconv.Unquote(string(f.TokText(f.Tok[b.Path()])))
	if importGroup(localPrefix, ap) != importGroup(localPrefix, bp) {
		return false
	}
	if ap != bp {
		return ap < bp
	}
	return storeImportName(f, a) < storeImportName(f, b)
}

func storeImportName(f *vx.File, is vx.ImportSpec) string {
	if is.Name() == 0 {
		return ""
	}
	return string(f.Name(f.Ident(is.Name()).NameID()))
}
