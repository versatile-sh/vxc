package ir_test

import (
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

type benchPackage struct {
	fset  *token.FileSet
	files []*ast.File
	info  *types.Info
	pkg   *types.Package
}

func checkStdlib(b *testing.B, path string) benchPackage {
	b.Helper()
	ctx := build.Default
	ctx.CgoEnabled = false
	bp, err := ctx.Import(path, filepath.Join(ctx.GOROOT, "src", path), 0)
	if err != nil {
		b.Fatal(err)
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, name := range bp.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(bp.Dir, name), nil, parser.SkipObjectResolution)
		if err != nil {
			b.Fatal(err)
		}
		files = append(files, f)
	}
	info := &types.Info{
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
		Scopes:     make(map[ast.Node]*types.Scope),
		Instances:  make(map[*ast.Ident]types.Instance),
	}
	conf := types.Config{Importer: importer.ForCompiler(fset, "source", nil)}
	pkg, err := conf.Check(path, fset, files, info)
	if err != nil {
		b.Fatal(err)
	}
	return benchPackage{fset, files, info, pkg}
}

func BenchmarkBuildStdlibIR(b *testing.B) {
	var corpus []benchPackage
	for _, path := range []string{"net/http", "go/types", "text/template", "encoding/json", "regexp/syntax"} {
		corpus = append(corpus, checkStdlib(b, path))
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		for _, c := range corpus {
			prog := ir.NewProgram(c.fset, ir.GlobalDebug|ir.LazyImports)
			for _, imp := range c.pkg.Imports() {
				prog.CreatePackage(imp, nil, nil, true)
			}
			prog.CreatePackage(c.pkg, c.files, c.info, false).Build()
		}
	}
}
