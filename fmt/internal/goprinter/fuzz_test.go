package goprinter_test

import (
	"bytes"
	"go/ast"
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

func FuzzPrintsAsGoPrinter(f *testing.F) {
	inputs, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", "go", "printer", "testdata", "*.input"))
	for _, in := range inputs {
		if data, err := os.ReadFile(in); err == nil {
			f.Add(data)
		}
	}
	f.Add([]byte("package a\n\nvar x = T{\n\tA:   1,\n\tBcd: f(x, y),\n}\n"))
	f.Fuzz(func(t *testing.T, src []byte) {
		for _, fumpt := range []bool{false, true} {
			want, ok := render(src, fumpt, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return std.Fprint(b, fs, f) })
			if !ok {
				return
			}
			got, _ := render(src, fumpt, func(b *bytes.Buffer, fs *token.FileSet, f *ast.File) error { return ours.Fprint(b, fs, f) })
			if !bytes.Equal(want, got) {
				t.Fatalf("goprinter differs from go/printer (gofumpt %v)", fumpt)
			}
		}
	})
}
