package ast_test

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/memguard"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const guardPR = "versatile-sh/vxc#237"

func TestAllocationCeilings(t *testing.T) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(memguard.Fixture)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	pre := func(ast.NodeID) bool { n++; return true }
	memguard.Check(t, []memguard.Row{
		{Name: "Walk, whole file", Op: func() { f.Walk(1, pre, nil) }, Allocs: 12, Bytes: 1592, PR: guardPR},
	})
}

func BenchmarkWalk(b *testing.B) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(memguard.Fixture)
	if err != nil {
		b.Fatal(err)
	}
	pre := func(ast.NodeID) bool { return true }
	b.ReportAllocs()
	for b.Loop() {
		f.Walk(1, pre, nil)
	}
}
