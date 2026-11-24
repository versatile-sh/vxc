package goimports

import (
	"context"
	"fmt"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/versatile-sh/vxc/fmt/internal/stdlib"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// LoadExports returns the package name and sorted exported names of the buildable files in dir, as goimports loads them:
// a file go/parser rejects is skipped, and each file adds the names go/parser's resolver puts in its package scope.
func LoadExports(ctx context.Context, bctx *build.Context, dir string, includeTest bool) (string, []string, error) {
	all, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	var files []string
	for _, fi := range all {
		name := fi.Name()
		if !strings.HasSuffix(name, ".go") || (!includeTest && strings.HasSuffix(name, "_test.go")) {
			continue
		}
		if match, err := bctx.MatchFile(dir, name); err == nil && match {
			files = append(files, name)
		}
	}
	if len(files) == 0 {
		return "", nil, fmt.Errorf("dir %v contains no buildable, non-test .go files", dir)
	}
	p := syntax.Parser{Bodies: syntax.All}
	var pkgName string
	var names, seen []string
	for _, name := range files {
		if err := ctx.Err(); err != nil {
			return "", nil, err
		}
		src, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			continue
		}
		f, err := p.Parse(src)
		if err != nil || f == nil {
			continue
		}
		pkg := string(f.Name(f.Ident(f.Root(1).Name()).NameID()))
		if pkg == "documentation" || includeTest && strings.HasSuffix(pkg, "_test") {
			continue
		}
		pkgName = pkg
		seen = packageScope(f, seen[:0])
		slices.Sort(seen)
		names = append(names, slices.Compact(seen)...)
	}
	slices.Sort(names)
	return pkgName, names, nil
}

func packageScope(f *vx.File, out []string) []string {
	add := func(id vx.NodeID) {
		name := f.Name(f.Ident(id).NameID())
		if r, _ := utf8.DecodeRune(name); unicode.IsUpper(r) {
			out = append(out, string(name))
		}
	}
	for _, d := range f.Root(1).Decls() {
		switch f.Kind[d] {
		case vx.KindFuncDecl:
			if fd := f.FuncDecl(d); fd.Recv() == 0 {
				add(fd.Name())
			}
		case vx.KindGenDecl:
		specs:
			for _, s := range f.GenDecl(d).Specs() {
				switch f.Kind[s] {
				case vx.KindValueSpec:
					for _, id := range f.ValueSpec(s).Names() {
						add(id)
					}
				case vx.KindTypeSpec:
					ts := f.TypeSpec(s)
					add(ts.Name())
					if ts.TypeParams() != 0 {
						break specs
					}
				}
			}
		}
	}
	return out
}

// PackageDirName returns the package name declared by the importable files of dir, as goimports reads it.
func PackageDirName(dir string) (string, error) { return packageDirToName(dir) }

// AssumedName is the package name goimports assumes for an import path before reading the package.
func AssumedName(importPath string) string { return ImportPathToAssumedName(importPath) }

// Candidate is a package that may provide a missing package name; Cached marks a directory that never changes.
type Candidate struct {
	Dir        string
	ImportPath string
	Cached     bool
}

// Search picks, among candidates, the package goimports would import for pkgName and symbols, or nil.
func Search(ctx context.Context, srcDir, filename, filePkg string, cands []Candidate, nameOf func(Candidate) string, pkgName string, symbols map[string]bool,
	load func(ctx context.Context, dir string, includeTest bool) (string, []string, error)) (*Candidate, error) {
	refs := References{pkgName: symbols}
	var found []pkgDistance
	byDir := map[string]Candidate{}
	for _, c := range cands {
		p := &pkg{dir: c.Dir, importPathShort: c.ImportPath}
		if !pkgIsCandidate(filename, refs, p) {
			continue
		}
		p.packageName = nameOf(c)
		if p.packageName != pkgName || (c.Dir == srcDir && filePkg == pkgName) || !CanUse(filename, c.Dir) {
			continue
		}
		byDir[c.Dir] = c
		found = append(found, pkgDistance{p, distance(srcDir, c.Dir)})
	}
	s := symbolSearcher{
		srcDir: srcDir,
		xtest:  len(filePkg) > 5 && filePkg[len(filePkg)-5:] == "_test",
		loadExports: func(ctx context.Context, p *pkg, includeTest bool) (string, []stdlib.Symbol, error) {
			name, names, err := load(ctx, p.dir, includeTest)
			syms := make([]stdlib.Symbol, len(names))
			for i, n := range names {
				syms[i] = stdlib.Symbol{Name: n}
			}
			return name, syms, err
		},
	}
	p, err := s.search(ctx, found, pkgName, symbols)
	if p == nil || err != nil {
		return nil, err
	}
	c := byDir[p.dir]
	return &c, nil
}

// Process runs goimports on src with the given Source: fix the imports unless opt.FormatOnly, then print.
func Process(ctx context.Context, filename string, src []byte, opt *Options, source Source, goroot string) ([]byte, error) {
	fset := token.NewFileSet()
	mode := parser.Mode(0)
	if opt.Comments {
		mode |= parser.ParseComments
	}
	if opt.AllErrors {
		mode |= parser.AllErrors
	}
	file, adjust, err := parse(fset, filename, src, mode, opt.Fragment)
	if err != nil {
		return nil, err
	}
	if !opt.FormatOnly {
		fixes, err := getFixesWithSource(ctx, fset, file, filename, goroot, nil, source)
		if err != nil {
			return nil, err
		}
		apply(fset, file, fixes)
	}
	return formatFile(fset, file, src, adjust, opt)
}

// Clean reports whether goimports would leave f, a gofmt-formatted file parsed with object resolution, unchanged; any
// failure answers no. Local is true when the answer came from f alone, without its siblings or the module graph.
func Clean(ctx context.Context, fset *token.FileSet, f *ast.File, filename, localPrefix string, source Source, goroot string) (clean, local bool) {
	abs, err := filepath.Abs(filename)
	if err != nil {
		return false, false
	}
	p := &pass{fset: fset, f: f, srcDir: filepath.Dir(abs), source: source, goroot: goroot}
	fixes, done := p.load(ctx)
	local = done
	if done {
		fixes = ensureEmbedImport(f, fixes)
	} else if fixes, err = getFixesWithSource(ctx, fset, f, filename, goroot, nil, source); err != nil {
		return false, false
	}
	if len(fixes) > 0 {
		return false, local
	}
	return layoutClean(fset, f, localPrefix), local
}

// LayoutClean reports whether goimports -format-only would leave f, a gofmt-formatted file, unchanged.
func LayoutClean(fset *token.FileSet, f *ast.File, localPrefix string) bool {
	return layoutClean(fset, f, localPrefix)
}

func layoutClean(fset *token.FileSet, f *ast.File, localPrefix string) bool {
	tf := fset.File(f.FileStart)
	decls := 0
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			continue
		}
		if len(g.Specs) == 0 {
			return false
		}
		if !declImports(g, "C") {
			decls++
		}
		if !g.Lparen.IsValid() {
			continue
		}
		if !runsClean(tf, f, g, localPrefix) {
			return false
		}
	}
	return decls <= 1 || len(f.Decls) <= 1
}

func runsClean(tf *token.File, f *ast.File, g *ast.GenDecl, localPrefix string) bool {
	for _, c := range f.Comments {
		if c.Pos() > g.Lparen && c.End() < g.Rparen {
			return false
		}
	}
	last := g.Specs[len(g.Specs)-1]
	if tf.Line(g.Rparen) > tf.Line(last.End())+1 {
		return false
	}
	for j := 1; j < len(g.Specs); j++ {
		prev, cur := g.Specs[j-1].(*ast.ImportSpec), g.Specs[j].(*ast.ImportSpec)
		if tf.Line(cur.Pos()) > 1+tf.Line(prev.End()) {
			continue
		}
		if tf.Line(cur.Pos()) != 1+tf.Line(prev.End()) || !specLess(localPrefix, prev, cur) {
			return false
		}
	}
	return true
}

func specLess(localPrefix string, a, b *ast.ImportSpec) bool {
	ap, _ := strconv.Unquote(a.Path.Value)
	bp, _ := strconv.Unquote(b.Path.Value)
	if importGroup(localPrefix, ap) != importGroup(localPrefix, bp) {
		return false
	}
	if ap != bp {
		return ap < bp
	}
	return importName(a) < importName(b)
}
