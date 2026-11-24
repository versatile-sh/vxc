package goast_test

import (
	"go/token"
	"testing"

	"github.com/versatile-sh/vxc/parser/goast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const spanSrc = `package p

// Doc for Pair.
type Pair[K comparable, V any] struct {
	Key K // key
	Val V
}

/* Doc for Map. */
type Map[K comparable, V any] map[K]Pair[K, V]

const (
	a, bb = 1, 2 // trailing
	ccc   = "x"
)

func F[T any](x T, ys ...int) (r T) { return x }

var v = map[string][]int{"k": {1, 2}}
`

func TestSpanMatchesConvertedDecls(t *testing.T) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse([]byte(spanSrc))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	file := goast.Convert(fset, "p.go", f)
	tf := fset.File(file.Package)
	decls := f.Root(1).Decls()
	if len(decls) != len(file.Decls) || len(decls) == 0 {
		t.Fatalf("decls = %d, want %d", len(decls), len(file.Decls))
	}
	for i, id := range decls {
		pos, end := goast.Span(f, id)
		wantPos, wantEnd := tf.Offset(file.Decls[i].Pos()), tf.Offset(file.Decls[i].End())
		if pos != wantPos || end != wantEnd {
			t.Errorf("decl %d: span = %d..%d, want %d..%d", i, pos, end, wantPos, wantEnd)
		}
	}
}
