package lint

import (
	"fmt"
	"go/token"
	"go/types"
	"testing"
)

type fakeImporter map[string]*types.Package

func (f fakeImporter) Import(path string) (*types.Package, error) {
	if p, ok := f[path]; ok {
		return p, nil
	}
	return nil, fmt.Errorf("unknown %s", path)
}

func TestTypeCheckResolvesImportsThroughTheImporterItIsGiven(t *testing.T) {
	dep := types.NewPackage("example.invalid/dep", "dep")
	dep.Scope().Insert(types.NewTypeName(token.NoPos, dep, "Flag", types.Typ[types.Uint32]))
	dep.MarkComplete()
	pkg := &Package{fset: token.NewFileSet(), files: map[string]*File{}, importer: fakeImporter{dep.Path(): dep}}
	f, err := NewFile("a.go", []byte("package a\n\nimport \"example.invalid/dep\"\n\nvar x dep.Flag\n"), pkg)
	if err != nil {
		t.Fatal(err)
	}
	pkg.files["a.go"] = f
	if err := pkg.TypeCheck(); err != nil {
		t.Fatalf("the given importer was not used: %v", err)
	}
}
