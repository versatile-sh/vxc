package syntax_test

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/memguard"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const guardPR = "versatile-sh/vxc#237"

func TestAllocationCeilings(t *testing.T) {
	lazy := &syntax.Parser{}
	all := &syntax.Parser{Bodies: syntax.All}
	parse := func(p *syntax.Parser) func() {
		return func() {
			if _, err := p.Parse(memguard.Fixture); err != nil {
				t.Fatal(err)
			}
		}
	}
	memguard.Check(t, []memguard.Row{
		{Name: "Parse, lazy bodies, warm parser", Op: parse(lazy), Allocs: 1, Bytes: 120, PR: guardPR},
		{Name: "Parse, every body, warm parser", Op: parse(all), Allocs: 8, Bytes: 296, PR: guardPR},
		{Name: "Parse, every body, parser kept", Keep: func() any {
			p := &syntax.Parser{Bodies: syntax.All}
			parse(p)()
			return p
		}, Live: 164 << 10, PR: guardPR},
	})
}
