package goimports

import (
	"bytes"
	"cmp"
	"context"
	"path/filepath"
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
	if f.Aborted || info.TooDeep || !formatOnly && !refsMatchImports(f, info, nil) {
		return false, false
	}
	return storeLayoutClean(f, localPrefix), true
}

// StoreCleanAmong is StoreClean for the file filename of a package, whose references may also name the package-level
// variables of its siblings; local is false when the answer read them.
func StoreCleanAmong(ctx context.Context, f *vx.File, info *semantic.Info, localPrefix, filename string, source Source) (clean, ok, local bool) {
	if f.Aborted || info.TooDeep {
		return false, false, true
	}
	local = true
	var globals map[string]bool
	if !refsMatchImports(f, info, func(name string) bool {
		if local {
			local, globals = false, siblingGlobals(ctx, source, filename, storeIdent(f, f.Root(1).Name()))
		}
		return globals[name]
	}) {
		return false, false, local
	}
	return storeLayoutClean(f, localPrefix), true, local
}

func siblingGlobals(ctx context.Context, source Source, filename, pkg string) map[string]bool {
	abs, err := filepath.Abs(filename)
	if err != nil {
		return nil
	}
	files, err := siblingsOf(ctx, source, filepath.Dir(abs), filename)
	if err != nil {
		return nil
	}
	globals := map[string]bool{}
	for _, s := range files {
		if s.pkg == pkg {
			s.addGlobals(globals)
		}
	}
	return globals
}

func refsMatchImports(f *vx.File, info *semantic.Info, sibling func(name string) bool) bool {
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
			covered = sibling != nil && sibling(name)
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
	return i < len(f.Comments) && f.TokEnd[f.Comments[i]] <= hi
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

// FixFree reports whether goimports would add or remove no import of f, resolved in info; false also when it cannot tell.
func FixFree(f *vx.File, info *semantic.Info) bool {
	return !f.Aborted && !info.TooDeep && refsMatchImports(f, info, nil)
}

// Group is the goimports section of an import path: standard library, third party, then the local prefixes.
func Group(localPrefix, importPath string) int { return importGroup(localPrefix, importPath) }

// HasEmbedComment reports whether f has a //go:embed directive, which goimports answers with an import fix.
func HasEmbedComment(f *vx.File) bool { return hasEmbedComment(f) }

type layoutSpec struct {
	text        []byte
	path, name  string
	group       int
	first, last int
}

func compareLayoutSpec(a, b layoutSpec) int {
	if c := cmp.Compare(a.group, b.group); c != 0 {
		return c
	}
	if c := strings.Compare(a.path, b.path); c != 0 {
		return c
	}
	return strings.Compare(a.name, b.name)
}

// LayoutRewrite returns src with its one import block sorted, deduplicated and grouped as goimports sorts it, as text.
// ok is false for a comment or a shape it does not cover, several import declarations, a duplicate, or "C".
func LayoutRewrite(f *vx.File, src []byte, localPrefix string) (out []byte, ok bool) {
	var g vx.GenDecl
	n := 0
	for _, d := range f.Root(1).Decls() {
		if f.Kind[d] != vx.KindGenDecl || f.TokKind[f.Tok[d]].Token().String() != "import" {
			break
		}
		n++
		g = f.GenDecl(d)
	}
	if n == 0 {
		return src, true
	}
	if n > 1 {
		return nil, false
	}
	if g.Lparen() == vx.NoTok {
		return src, true
	}
	specs := g.Specs()
	lp, rp := f.TokOff[g.Lparen()], f.TokOff[g.Rparen()]
	if len(specs) == 0 || commentWithin(f, lp, rp) {
		return nil, false
	}
	if lineOfOffset(f, specNameStart(f, f.ImportSpec(specs[0]))) != lineOfOffset(f, lp)+1 {
		return nil, false
	}
	last := f.ImportSpec(specs[len(specs)-1])
	if lineOfOffset(f, rp) != lineOfOffset(f, f.TokEnd[f.Tok[last.Path()]])+1 {
		return nil, false
	}
	list := make([]layoutSpec, 0, len(specs))
	seen := make(map[string]bool, len(specs))
	for _, id := range specs {
		is := f.ImportSpec(id)
		path, err := strconv.Unquote(string(f.TokText(f.Tok[is.Path()])))
		if err != nil || path == "C" {
			return nil, false
		}
		name := storeImportName(f, is)
		key := name + " " + path
		if seen[key] {
			return nil, false
		}
		seen[key] = true
		start, end := specNameStart(f, is), f.TokEnd[f.Tok[is.Path()]]
		first, last := lineOfOffset(f, start), lineOfOffset(f, end)
		if first != last || len(list) > 0 && list[len(list)-1].last >= first {
			return nil, false
		}
		list = append(list, layoutSpec{text: src[start:end], path: path, name: name, group: importGroup(localPrefix, path), first: first, last: last})
	}
	var b bytes.Buffer
	b.Grow(len(src) + 2*len(list))
	b.Write(src[:lp+1])
	b.WriteByte('\n')
	for i := 0; i < len(list); {
		j := i + 1
		for j < len(list) && list[j].first <= list[j-1].last+1 {
			j++
		}
		run := list[i:j]
		slices.SortFunc(run, compareLayoutSpec)
		if i > 0 {
			b.WriteByte('\n')
		}
		for k, s := range run {
			if k > 0 && s.group != run[k-1].group {
				b.WriteByte('\n')
			}
			b.WriteByte('\t')
			b.Write(s.text)
			b.WriteByte('\n')
		}
		i = j
	}
	b.Write(src[rp:])
	return b.Bytes(), true
}
