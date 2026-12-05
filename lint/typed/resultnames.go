package typed

import (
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

type resultNameMemo struct {
	once    sync.Once
	renamed map[string]bool
	single  sync.Map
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
	if d == nil || d == n || d.root || len(d.pkg.CgoFiles) > 0 {
		return false
	}
	pos := fset.Position(fn.Pos())
	key := fmt.Sprintf("%s:%d:%d", pos.Filename, pos.Line, pos.Column)
	if v, ok := d.rv.single.Load(key); ok {
		return v.(bool) && d.renamedResults()[key]
	}
	cand := declaresRangeReturn(pos)
	d.rv.single.Store(key, cand)
	return cand && d.renamedResults()[key]
}

func declaresRangeReturn(pos token.Position) bool {
	fs := token.NewFileSet()
	f, _ := parser.ParseFile(fs, pos.Filename, nil, parser.SkipObjectResolution)
	if f == nil {
		return false
	}
	for _, decl := range f.Decls {
		if fd, ok := decl.(*ast.FuncDecl); ok && fs.Position(fd.Name.Pos()).Line == pos.Line && fs.Position(fd.Name.Pos()).Column == pos.Column {
			return returnsInRange(fd.Type, fd.Body, func(ast.Expr) bool { return true })
		}
	}
	return false
}

func (n *node) renamedResults() map[string]bool {
	n.rv.once.Do(func() {
		n.rv.renamed = map[string]bool{}
		fset := token.NewFileSet()
		var syntax []*ast.File
		for _, name := range n.files() {
			f, _ := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
			if f != nil {
				syntax = append(syntax, f)
			}
		}
		info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
		imp := &importer{n: n, fset: fset, imports: map[string]*types.Package{"unsafe": types.Unsafe}}
		conf := types.Config{Importer: imp, Error: func(error) {}, Sizes: types.SizesFor("gc", n.g.env.GOARCH), GoVersion: n.goVersion()}
		_, _ = conf.Check(n.pkg.Path(), fset, syntax, info)
		isFunc := func(x ast.Expr) bool {
			t := info.TypeOf(x)
			if t == nil {
				return false
			}
			_, ok := t.Underlying().(*types.Signature)
			return ok
		}
		for _, f := range syntax {
			for _, decl := range f.Decls {
				fd, ok := decl.(*ast.FuncDecl)
				if !ok || fd.Body == nil || !returnsInRange(fd.Type, fd.Body, isFunc) {
					continue
				}
				p := fset.Position(fd.Name.Pos())
				n.rv.renamed[fmt.Sprintf("%s:%d:%d", p.Filename, p.Line, p.Column)] = true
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
