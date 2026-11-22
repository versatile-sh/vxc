package syntax_test

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/memguard"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const ballastPR = "versatile-sh/vxc#273"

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
		{Name: "Parse, lazy bodies, warm parser", Op: parse(lazy), Allocs: 0, PR: ballastPR},
		{Name: "Parse, every body, warm parser", Op: parse(all), Allocs: 7, Bytes: 168, PR: ballastPR},
		{Name: "Parse, every body, parser kept", Keep: func() any {
			p := &syntax.Parser{Bodies: syntax.All}
			parse(p)()
			return p
		}, Live: 138 << 10, PR: ballastPR},
	})
}
