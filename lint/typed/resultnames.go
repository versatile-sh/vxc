package typed

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/wrapcheck"
)

type resultNameMemo struct {
	init    sync.Once
	fset    *token.FileSet
	files   map[string]*resultNameFile
	once    sync.Once
	renamed map[string]bool
}

type resultNameFile struct {
	once  sync.Once
	ast   *ast.File
	cands map[string]bool
}

func (n *node) installResultNames(pkg *types.Package, fset *token.FileSet) func() {
	if !slices.ContainsFunc(n.run, func(a *analysis.Analyzer) bool { return a.Name == wrapcheck.Analyzer.Name }) {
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

func (n *node) resultNameFile(name string) *resultNameFile {
	n.rv.init.Do(func() {
		n.rv.fset = token.NewFileSet()
		n.rv.files = map[string]*resultNameFile{}
		for _, f := range n.files() {
			n.rv.files[f] = &resultNameFile{}
		}
	})
	f := n.rv.files[name]
	if f == nil {
		return nil
	}
	f.once.Do(func() {
		src, err := os.ReadFile(filepath.Clean(name))
		if err != nil {
			return
		}
		f.ast, _ = parser.ParseFile(n.rv.fset, name, cgoLines(n.pkg.Dir, name, src, n.pkg.CgoFiles), parser.SkipObjectResolution)
		if f.ast == nil {
			return
		}
		f.cands = map[string]bool{}
		for _, decl := range f.ast.Decls {
			if fd, ok := decl.(*ast.FuncDecl); ok && returnsInRange(fd.Type, fd.Body, mayBeFunc) {
				f.cands[positionKey(n.rv.fset.PositionFor(fd.Name.Pos(), false))] = true
			}
		}
	})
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
		for _, name := range n.files() {
			if f := n.resultNameFile(name); f != nil && f.ast != nil {
				syntax = append(syntax, f.ast)
			}
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		imp := &importer{n: n, fset: n.rv.fset, imports: map[string]*types.Package{"unsafe": types.Unsafe}}
		conf := types.Config{Importer: imp, Error: func(error) {}, FakeImportC: len(n.pkg.Compiled) == 0, Sizes: types.SizesFor("gc", n.g.env.GOARCH), GoVersion: n.goVersion()}
		_, _ = conf.Check(n.pkg.Path(), n.rv.fset, syntax, info)
		isFunc := func(x ast.Expr) bool {
			t := info.TypeOf(x)
			return t != nil && rangesOverFunc(t)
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

func rangesOverFunc(t types.Type) bool {
	tp, ok := t.(*types.TypeParam)
	if !ok {
		_, ok := t.Underlying().(*types.Signature)
		return ok
	}
	iface, _ := tp.Constraint().Underlying().(*types.Interface)
	if iface == nil {
		return false
	}
	for i := range iface.NumEmbeddeds() {
		e := iface.EmbeddedType(i)
		if u, ok := e.(*types.Union); ok {
			for j := range u.Len() {
				if _, ok := u.Term(j).Type().Underlying().(*types.Signature); ok {
					return true
				}
			}
			continue
		}
		if _, ok := e.Underlying().(*types.Signature); ok {
			return true
		}
	}
	return false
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
