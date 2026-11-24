package goimports

import (
	"context"
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func goParserExports(bctx *build.Context, dir string, includeTest bool) (string, []string, bool) {
	all, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, false
	}
	var pkgName string
	var names []string
	found := false
	fset := token.NewFileSet()
	for _, fi := range all {
		name := fi.Name()
		if !strings.HasSuffix(name, ".go") || (!includeTest && strings.HasSuffix(name, "_test.go")) {
			continue
		}
		if match, err := bctx.MatchFile(dir, name); err != nil || !match {
			continue
		}
		found = true
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil || f.Name.Name == "documentation" || includeTest && strings.HasSuffix(f.Name.Name, "_test") {
			continue
		}
		pkgName = f.Name.Name
		for n := range f.Scope.Objects {
			if ast.IsExported(n) {
				names = append(names, n)
			}
		}
	}
	slices.Sort(names)
	return pkgName, names, found
}

func sameExports(t *testing.T, dir string, includeTest bool) {
	t.Helper()
	bctx := build.Default
	wantName, wantNames, found := goParserExports(&bctx, dir, includeTest)
	name, names, err := LoadExports(context.Background(), &bctx, dir, includeTest)
	if !found {
		if err == nil {
			t.Errorf("%s: no buildable file, want an error", dir)
		}
		return
	}
	if err != nil || name != wantName || !slices.Equal(names, wantNames) {
		t.Errorf("%s (tests %v): got %q %v %v, want %q %v", dir, includeTest, name, len(names), err, wantName, len(wantNames))
	}
}

func TestLoadExportsMatchesGoParserScopeOnGOROOT(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src")
	if testing.Short() {
		root = filepath.Join(root, "go")
	}
	dirs := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return err
		}
		dirs++
		sameExports(t, path, false)
		sameExports(t, path, true)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if dirs < 10 {
		t.Fatalf("walked %d directories under %s", dirs, root)
	}
}

func TestLoadExportsSkipsFilesGoParserRejects(t *testing.T) {
	cases := map[string]string{
		"good.go":   "package p\n\nconst A, b = 1, 2\n\nvar (\n\tC int\n\t_ = 3\n)\n\ntype D[T any] struct{}\n\nfunc E() {}\n\nfunc (D[T]) M() {}\n\nfunc init() {}\n\nfunc F() {}\n\nvar F int\n",
		"body.go":   "package p\n\nfunc G() { x := }\n",
		"top.go":    "package p\n\nfunc H(\n",
		"bom.go":    "\ufeffpackage p\n\nvar I int\n",
		"utf8.go":   "package p\n\nvar J = \"\xff\"\n",
		"other.go":  "package q\n\nvar K, L int\n",
		"group.go":  "package p\n\ntype (\n\tO int\n\tP[T any] Q[T]\n\tQ[T any] int\n\tR int\n)\n\ntype S int\n",
		"x_test.go": "package p_test\n\nvar M int\n",
		"y_test.go": "package p\n\nvar N int\n",
	}
	for name, src := range cases {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		sameExports(t, dir, false)
		sameExports(t, dir, true)
	}
	dir := t.TempDir()
	for name, src := range cases {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	sameExports(t, dir, false)
	sameExports(t, dir, true)
}

func FuzzLoadExportsMatchesGoParserScope(f *testing.F) {
	f.Add("package p\n\nvar A, b int\n\nfunc C() {}\n\ntype D int\n")
	f.Add("package p\n\nfunc (r R) M() { if x { } }\n\nconst E = iota\n")
	f.Add("package p\n\nfunc F() { x := }\n")
	f.Add("package p\n\ntype (\n\tA[P any] B[P]\n\tB[P any] int\n)\n")
	f.Fuzz(func(t *testing.T, src string) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "a.go"), []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
		sameExports(t, dir, false)
	})
}
