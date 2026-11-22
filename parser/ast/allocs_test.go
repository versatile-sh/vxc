package ast_test

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/memguard"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const walkerPR = "versatile-sh/vxc#244"

func TestAllocationCeilings(t *testing.T) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(memguard.Fixture)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	pre := func(ast.NodeID) bool { n++; return true }
	var w ast.Walker
	memguard.Check(t, []memguard.Row{
		{Name: "Walk, whole file", Op: func() { f.Walk(1, pre, nil) }, Allocs: 3, Bytes: 944, PR: walkerPR},
		{Name: "Walker.Walk, whole file, warm walker", Op: func() { w.Walk(f, 1, pre, nil) }, Allocs: 0, PR: walkerPR},
	})
}

func BenchmarkWalk(b *testing.B) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(memguard.Fixture)
	if err != nil {
		b.Fatal(err)
	}
	pre := func(ast.NodeID) bool { return true }
	var w ast.Walker
	b.ReportAllocs()
	for b.Loop() {
		w.Walk(f, 1, pre, nil)
	}
}
