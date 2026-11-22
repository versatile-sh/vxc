package syntax

import (
	"errors"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/scan"
)

const src = `package p

// F has a body the parser does not enter.
func F(a, b int) (int, error) {
	if a > b { return a, nil }
	return b, nil
}

var g = func() { panic("lazy") }
`

func TestBodiesStayLazy(t *testing.T) {
	var p Parser
	f, err := p.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	blocks := 0
	f.Each(ast.KindBlockStmt, func(id ast.NodeID) {
		blocks++
		if open := f.Tok[id]; f.TokKind[open] != scan.Lbrace || f.TokKind[f.Match[open]] != scan.Rbrace {
			t.Errorf("block %d does not span its braces", id)
		}
	})
	if blocks != 2 {
		t.Fatalf("blocks = %d, want 2", blocks)
	}
	f.Each(ast.KindIdent, func(id ast.NodeID) {
		if string(f.Name(f.Ident(id).NameID())) == "panic" {
			t.Error("an identifier inside a body was parsed")
		}
	})
}

func TestParentsAndWalkCoverEveryNode(t *testing.T) {
	var p Parser
	f, err := p.Parse([]byte(src + "type G[P *int | string] struct{}\n"))
	if err != nil {
		t.Fatal(err)
	}
	seen := 0
	f.Walk(1, func(id ast.NodeID) bool {
		seen++
		if id != 1 && f.Parent[id] == 0 {
			t.Errorf("node %d (%s) has no parent", id, f.Kind[id])
		}
		return true
	}, nil)
	live := 0
	for _, k := range f.Kind {
		if k != ast.KindNone {
			live++
		}
	}
	if seen != live {
		t.Fatalf("walk saw %d nodes, the store holds %d live ones", seen, live)
	}
}

func TestReplacedNodesAreDropped(t *testing.T) {
	var p Parser
	f, err := p.Parse([]byte("package p\ntype T[P *C | D, Q ~int] struct{}\ntype U[P interface{ M() }] int\ntype A [N * 2]int\n"))
	if err != nil {
		t.Fatal(err)
	}
	reached := map[ast.NodeID]bool{}
	f.Walk(1, func(id ast.NodeID) bool { reached[id] = true; return true }, nil)
	for id, k := range f.Kind {
		if k != ast.KindNone && !reached[ast.NodeID(id)] {
			t.Errorf("node %d (%s) is live but unreachable", id, k)
		}
	}
}

func TestNamesAreInterned(t *testing.T) {
	var p Parser
	f, err := p.Parse([]byte("package p\nvar a, b, a2 = a, b, a\n"))
	if err != nil {
		t.Fatal(err)
	}
	ids := map[string]uint32{}
	f.Each(ast.KindIdent, func(id ast.NodeID) {
		n := f.Ident(id).NameID()
		name := string(f.Name(n))
		if prev, ok := ids[name]; ok && prev != n {
			t.Errorf("%s has name ids %d and %d", name, prev, n)
		}
		ids[name] = n
	})
	if len(ids) != 4 {
		t.Fatalf("names = %v, want p, a, b, a2", ids)
	}
}

func TestRejects(t *testing.T) {
	for _, in := range []string{
		"package p\nfunc f() {",
		"package p\nvar x = )",
		"package p\nvar x = \"unterminated\n",
		"package p\nimport \"a\"\nvar x int\nimport \"b\"\n",
		"package p\nfunc f(a int, b)\n",
	} {
		var p Parser
		_, err := p.Parse([]byte(in))
		var e ParseErrors
		if !errors.As(err, &e) || len(e) == 0 {
			t.Errorf("%q: err = %v, want a syntax error", in, err)
		}
	}
}

func TestExpectedErrorsNameTheTokenAsGoParserDoes(t *testing.T) {
	for in, want := range map[string]string{
		"package p\nconst = 1\n":          "expected 'IDENT', found '='",
		"package 1\n":                     "expected 'IDENT', found 1",
		"package p\nvar x = L:\n":         "expected ';', found ':'",
		"package p\nvar\n":                "expected 'IDENT', found 'EOF'",
		"package p\nimport \"a\" \"b\"\n": "expected ';', found \"b\"",
		"package p\npackage q\n":          "expected declaration, found 'package'",
		"package p\nvar f func\n= 1":      "expected '(', found '='",
	} {
		var p Parser
		_, err := p.Parse([]byte(in))
		var e ParseErrors
		if !errors.As(err, &e) || len(e) == 0 || !strings.Contains(e[0].Msg, want) {
			t.Errorf("%q: err = %v, want %q, as go/parser says", in, err, want)
		}
	}
}
