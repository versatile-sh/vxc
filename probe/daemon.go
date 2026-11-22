package probe

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"time"

	"golang.org/x/tools/go/packages"

	"github.com/versatile-sh/go-versatile-lint/port"
)

// Recheck is the latency distribution of re-type-checking one package against dependencies kept in memory.
type Recheck struct {
	Load        time.Duration
	Rechecked   int
	P50         time.Duration
	P90         time.Duration
	Max         time.Duration
	UncheckedFn int
}

type resident map[string]*types.Package

func (m resident) Import(path string) (*types.Package, error) {
	if p, ok := m[path]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("package %s is not resident", path)
}

// Daemon loads every package once, then re-parses and re-checks up to limit root packages one at a time,
// running one typed rule (calls whose error result is discarded), as a resident linter would on save.
func Daemon(now port.Clock, dir, pattern string, limit int) (Recheck, error) {
	start := now()
	mode := packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles | packages.NeedImports |
		packages.NeedSyntax | packages.NeedTypes | packages.NeedTypesInfo | packages.NeedDeps
	pkgs, err := packages.Load(&packages.Config{Mode: mode, Dir: dir}, pattern)
	if err != nil {
		return Recheck{}, err
	}
	out := Recheck{Load: now().Sub(start)}
	errType := types.Universe.Lookup("error").Type()
	var ds []time.Duration
	for _, p := range pkgs {
		if len(ds) >= limit || len(p.CompiledGoFiles) == 0 {
			continue
		}
		imp := resident{}
		for path, ip := range p.Imports {
			imp[path] = ip.Types
		}
		t := now()
		n, err := recheck(p.PkgPath, p.CompiledGoFiles, imp, errType)
		if err != nil {
			return Recheck{}, err
		}
		out.UncheckedFn += n
		ds = append(ds, now().Sub(t))
	}
	if len(ds) == 0 {
		return out, nil
	}
	slices.Sort(ds)
	out.Rechecked, out.P50, out.P90, out.Max = len(ds), ds[len(ds)/2], ds[len(ds)*9/10], ds[len(ds)-1]
	return out, nil
}

func recheck(path string, files []string, imp types.Importer, errType types.Type) (int, error) {
	fset := token.NewFileSet()
	var syntax []*ast.File
	for _, name := range files {
		src, err := os.ReadFile(name)
		if err != nil {
			return 0, err
		}
		if f, err := parser.ParseFile(fset, name, src, parser.ParseComments|parser.SkipObjectResolution); err == nil {
			syntax = append(syntax, f)
		}
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	conf := types.Config{Importer: imp, Error: func(error) {}}
	_, _ = conf.Check(path, fset, syntax, info)
	n := 0
	for _, f := range syntax {
		ast.Inspect(f, func(x ast.Node) bool {
			es, ok := x.(*ast.ExprStmt)
			if !ok {
				return true
			}
			if call, ok := es.X.(*ast.CallExpr); ok {
				if tv, ok := info.Types[call]; ok && tv.Type != nil && types.Identical(tv.Type, errType) {
					n++
				}
			}
			return true
		})
	}
	return n, nil
}
