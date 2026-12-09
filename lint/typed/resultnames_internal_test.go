package typed

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestResultNamesKeepNoSyntaxPastThePackageCheck(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"cand.go":  "package dep\n\nfunc seq(yield func(int) bool) {}\n\nfunc Find() error {\n\tfor range seq {\n\t\treturn nil\n\t}\n\treturn nil\n}\n\nfunc plain() int {\n\tx := 0\n\tx++\n\treturn x\n}\n",
		"slice.go": "package dep\n\nfunc Slice() error {\n\tfor range []int{1} {\n\t\treturn nil\n\t}\n\treturn nil\n}\n",
		"none.go":  "package dep\n\nfunc None() error { return nil }\n",
	}
	var names []string
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		names = append(names, name)
	}
	n := &node{pkg: &Package{ID: "example.com/dep", Dir: dir, GoFiles: names}, g: &graph{ext: hosted, env: Env{GOARCH: "amd64"}, opts: Options{Dir: dir}}}
	cand := n.resultNameFile(filepath.Join(dir, "cand.go"))
	if len(cand.cands) != 1 {
		t.Fatalf("cand.go: %d candidates, want 1", len(cand.cands))
	}
	for _, name := range []string{"slice.go", "none.go"} {
		if f := n.resultNameFile(filepath.Join(dir, name)); len(f.cands) != 0 {
			t.Errorf("%s: %d candidates, want 0", name, len(f.cands))
		}
	}
	if typ := reflect.TypeFor[resultNameFile](); holdsSyntax(typ, map[reflect.Type]bool{}) {
		t.Errorf("%v can keep a parsed file alive after the package check, even when renamedResults never runs", typ)
	}
	renamed := n.renamedResults()
	if len(renamed) != 1 {
		t.Errorf("renamed = %v, want only Find", renamed)
	}
}

func holdsSyntax(t reflect.Type, seen map[reflect.Type]bool) bool {
	if seen[t] {
		return false
	}
	seen[t] = true
	if t.PkgPath() == "go/ast" {
		return true
	}
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Array, reflect.Chan:
		return holdsSyntax(t.Elem(), seen)
	case reflect.Map:
		return holdsSyntax(t.Key(), seen) || holdsSyntax(t.Elem(), seen)
	case reflect.Struct:
		for i := range t.NumField() {
			if holdsSyntax(t.Field(i).Type, seen) {
				return true
			}
		}
	}
	return false
}
