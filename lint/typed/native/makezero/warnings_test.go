package makezero

import (
	"bytes"
	"go/ast"
	"go/token"
	"testing"
)

func TestMissingObjectWarning(t *testing.T) {
	buf := new(bytes.Buffer)
	prev := warnings
	warnings = buf
	t.Cleanup(func() { warnings = prev })

	fset := token.NewFileSet()
	file := fset.AddFile("f.go", -1, 10)
	ident := &ast.Ident{Name: "xs", NamePos: file.Pos(4)}
	v := &visitor{fset: fset}

	if v.hasNonZeroInitialLength(ident) {
		t.Fatal("hasNonZeroInitialLength = true, want false")
	}

	want := "makezero: could not determine with \"xs\" at f.go:1:5 is a slice (missing object type)\n"
	if got := buf.String(); got != want {
		t.Fatalf("warning = %q, want %q", got, want)
	}
}
