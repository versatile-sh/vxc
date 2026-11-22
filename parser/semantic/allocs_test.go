package semantic_test

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/memguard"
	"github.com/versatile-sh/vxc/parser/semantic"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const guardPR = "versatile-sh/vxc#237"

func TestAllocationCeilings(t *testing.T) {
	p := &syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse(memguard.Fixture)
	if err != nil {
		t.Fatal(err)
	}
	var r semantic.Resolver
	var info semantic.Info
	memguard.Check(t, []memguard.Row{
		{Name: "Resolve, warm resolver", Op: func() { r.Resolve(f, &info) }, Allocs: 282, Bytes: 15920, PR: guardPR},
	})
}
