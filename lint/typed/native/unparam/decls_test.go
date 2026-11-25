package unparam

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, src := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDeclarationsCountAsUpstreamParsesTheDirectory(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"a.go":       "package p\n\ntype T struct{}\n\nfunc f() {}\n\nfunc (*T) m() {}\n",
		"b_other.go": "//go:build other\n\npackage p\n\nfunc f() {}\n\nfunc (T) m() {}\n",
		"c_test.go":  "package p_test\n\nfunc f() {}\n",
	})
	if !multiplyDeclared(map[string]*dirDecls{}, nil, dir, "p", "f") || !multiplyDeclared(map[string]*dirDecls{}, nil, dir, "p", "T.m") || multiplyDeclared(map[string]*dirDecls{}, nil, dir, "p_test", "f") {
		t.Fatal("the declarations of every file of the directory were not counted by package")
	}
	write(t, dir, map[string]string{"b_other.go": "//go:build other\n\npackage p\n\nfunc f( {}\n"})
	if multiplyDeclared(map[string]*dirDecls{}, nil, dir, "p", "f") {
		t.Fatal("a file that does not parse makes upstream count nothing, and a changed file must be read again")
	}
	if multiplyDeclared(map[string]*dirDecls{}, nil, filepath.Join(dir, "missing"), "p", "f") {
		t.Fatal("a directory that cannot be read counts nothing")
	}
	write(t, dir, map[string]string{"b_other.go": "package p\n\nfunc (x [2]int) g() {}\n"})
	defer func() {
		if recover() == nil {
			t.Fatal("a receiver upstream cannot name panics there, and must here")
		}
	}()
	multiplyDeclared(map[string]*dirDecls{}, nil, dir, "p", "f")
}
