package typed

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/wrapcheck"
)

const resultNamesAnalyzer = "wrapcheck"

type resultNameMemo struct {
	init    sync.Once
	fset    *token.FileSet
	files   map[string]*resultNameFile
	once    sync.Once
	renamed map[string]bool
}

type resultNameFile struct {
	once  sync.Once
	cands map[string]bool
}

func (n *node) installResultNames(pkg *types.Package, fset *token.FileSet) func() {
	if !slices.ContainsFunc(n.run, func(a *analysis.Analyzer) bool { return a.Name == resultNamesAnalyzer }) {
		return func() {}
	}
	return wrapcheck.SetResultNames(pkg, func(fs *token.FileSet, fn *types.Func) bool { return n.compilerNamesResults(fs, fn) })
}

func (n *node) compilerNamesResults(fset *token.FileSet, fn *types.Func) bool {
	if fn.Pkg() == nil || !fn.Pos().IsValid() {
		return false
	}
	id := fn.Pkg().Path()
	if m, ok := n.pkg.ImportMap[id]; ok {
		id = m
	}
	d := n.g.byID[id]
	if d == nil || d == n || d.root {
		return false
	}
	pos := fset.PositionFor(fn.Pos(), false)
	f := d.resultNameFile(pos.Filename)
	if f == nil {
		return false
	}
	key := positionKey(pos)
	return f.cands[key] && d.renamedResults()[key]
}

func positionKey(p token.Position) string {
	return fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)
}

func (n *node) resultNameFiles() map[string]*resultNameFile {
	n.rv.init.Do(func() {
		n.rv.fset = token.NewFileSet()
		n.rv.files = map[string]*resultNameFile{}
		for _, f := range n.files() {
			n.rv.files[f] = &resultNameFile{}
		}
	})
	return n.rv.files
}

func (n *node) resultNameFile(name string) *resultNameFile {
	f := n.resultNameFiles()[name]
	if f == nil {
		return nil
	}
	f.once.Do(func() {
		if syntax := n.parseResultNameFile(name, true); syntax != nil {
			f.cands = rangeReturnCandidates(n.rv.fset, syntax)
		}
	})
	return f
}

func (n *node) parseResultNameFile(name string, prefilter bool) *ast.File {
	src, err := n.readSource(name)
	if err != nil || prefilter && !bytes.Contains(src, []byte("range")) {
		return nil
	}
	f, _ := parser.ParseFile(n.rv.fset, name, cgoLines(n.pkg.Dir, name, src, n.pkg.CgoFiles), parser.SkipObjectResolution)
	return f
}

func rangeReturnCandidates(fset *token.FileSet, f *ast.File) map[string]bool {
	var cands map[string]bool
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && returnsInRange(fd.Type, fd.Body, mayBeFunc) {
			if cands == nil {
				cands = map[string]bool{}
			}
			cands[positionKey(fset.PositionFor(fd.Name.Pos(), false))] = true
		}
	}
	return cands
}

func stripBodies(fset *token.FileSet, f *ast.File, keep map[string]bool) *ast.File {
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && !keep[positionKey(fset.PositionFor(fd.Name.Pos(), false))] {
			fd.Body = nil
		}
	}
	f.Comments = nil
	return f
}

func mayBeFunc(x ast.Expr) bool {
	switch x.(type) {
	case *ast.BasicLit, *ast.CompositeLit, *ast.SliceExpr:
		return false
	}
	return true
}

func (n *node) renamedResults() map[string]bool {
	n.rv.once.Do(func() {
		n.rv.renamed = map[string]bool{}
		var syntax []*ast.File
		files := n.resultNameFiles()
		for _, name := range n.files() {
			rf := files[name]
			var fresh *ast.File
			rf.once.Do(func() {
				if fresh = n.parseResultNameFile(name, false); fresh != nil {
					rf.cands = rangeReturnCandidates(n.rv.fset, fresh)
				}
			})
			f := fresh
			if f == nil {
				f = n.parseResultNameFile(name, false)
			}
			if f != nil {
				syntax = append(syntax, stripBodies(n.rv.fset, f, rf.cands))
			}
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		imp := &importer{n: n, fset: n.rv.fset, imports: map[string]*types.Package{"unsafe": types.Unsafe}}
		conf := types.Config{Importer: imp, Error: func(error) {}, FakeImportC: len(n.pkg.Compiled) == 0, Sizes: types.SizesFor("gc", n.g.env.GOARCH), GoVersion: n.goVersion()}
		_, _ = conf.Check(n.pkg.Path(), n.rv.fset, syntax, info)
		isFunc := func(x ast.Expr) bool {
			t := info.TypeOf(x)
			return t != nil && wrapcheck.RangesOverFunc(t)
		}
		for _, f := range syntax {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil || !returnsInRange(fd.Type, fd.Body, isFunc) {
					continue
				}
				n.rv.renamed[positionKey(n.rv.fset.PositionFor(fd.Name.Pos(), false))] = true
			}
		}
	})
	return n.rv.renamed
}

func returnsInRange(ft *ast.FuncType, body *ast.BlockStmt, isFunc func(ast.Expr) bool) bool {
	if body == nil || ft.Results == nil || !slices.ContainsFunc(ft.Results.List, func(f *ast.Field) bool {
		return len(f.Names) == 0 || slices.ContainsFunc(f.Names, func(id *ast.Ident) bool { return id.Name == "_" })
	}) {
		return false
	}
	found := false
	var walk func(n ast.Node, inRange bool)
	walk = func(root ast.Node, inRange bool) {
		ast.Inspect(root, func(x ast.Node) bool {
			if found {
				return false
			}
			switch v := x.(type) {
			case *ast.FuncLit:
				return false
			case *ast.ReturnStmt:
				if inRange && len(v.Results) > 0 {
					found = true
				}
			case *ast.RangeStmt:
				if isFunc(v.X) {
					walk(v.Body, true)
					return false
				}
			}
			return true
		})
	}
	walk(body, false)
	return found
}
