package goconst

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"path/filepath"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
)

func TestDuplicateNamedRelativeToEachRunWorkdir(t *testing.T) {
	root := t.TempDir()
	name := filepath.Join(root, "sub", "c.go")
	settings := map[string]any{"find-duplicates": true}
	var wg sync.WaitGroup
	for wd, want := range map[string]string{
		root:                       "This constant is a duplicate of `First` at sub/c.go:3:7",
		filepath.Join(root, "sub"): "This constant is a duplicate of `First` at c.go:3:7",
	} {
		a, err := ConfigureAt(settings, wd)
		if err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				if got := duplicates(t, a, name); len(got) != 1 || got[0] != want {
					t.Errorf("workdir %s: got %q, want %q", wd, got, want)
					return
				}
			}
		}()
	}
	wg.Wait()
}

func duplicates(t *testing.T, a *analysis.Analyzer, name string) []string {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, name, "package p\n\nconst First = \"dupvalue\"\nconst Second = \"dupvalue\"\n", 0)
	if err != nil {
		t.Error(err)
		return nil
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	if _, err := (&types.Config{Importer: importer.Default()}).Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Error(err)
		return nil
	}
	var out []string
	pass := &analysis.Pass{Analyzer: a, Fset: fset, Files: []*ast.File{f}, TypesInfo: info, Report: func(d analysis.Diagnostic) { out = append(out, d.Message) }}
	if _, err := a.Run(pass); err != nil {
		t.Error(err)
	}
	return out
}
