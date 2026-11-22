package semantic

import (
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

const src = `package p

import "time"

var now = time.Now

func f(time int) int {
	x := time
L:
	for x > 0 {
		x--
		continue L
	}
	return now().Second() + x
}
`

func TestResolution(t *testing.T) {
	p := syntax.Parser{Bodies: syntax.All}
	f, err := p.Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	var r Resolver
	var info Info
	r.Resolve(f, &info)
	refs := map[string][]string{}
	f.Each(ast.KindIdent, func(id ast.NodeID) {
		name := string(f.Name(f.Ident(id).NameID()))
		to := "-"
		if sym, ok := info.Of(id); ok {
			to = info.Kind[sym].String() + " " + f.Kind[info.Decl[sym]].String()
		}
		refs[name] = append(refs[name], to)
	})
	for name, want := range map[string][]string{
		"time": {"-", "var Field", "var Field"},
		"now":  {"var ValueSpec", "var ValueSpec"},
		"x":    {"var AssignStmt", "var AssignStmt", "var AssignStmt", "var AssignStmt"},
		"L":    {"label LabeledStmt", "label LabeledStmt"},
		"f":    {"func FuncDecl"},
	} {
		got := refs[name]
		if len(got) != len(want) {
			t.Errorf("%s: %v, want %v", name, got, want)
			continue
		}
		for i := range got {
			if got[i] != want[i] {
				t.Errorf("%s: %v, want %v", name, got, want)
				break
			}
		}
	}
	var unresolved []string
	for _, id := range info.Unresolved {
		if !info.IsUnresolved(id) || info.Declares(id) {
			t.Errorf("node %d is listed as unresolved but IsUnresolved says no", id)
		}
		unresolved = append(unresolved, string(f.Name(f.Ident(id).NameID())))
	}
	if len(unresolved) != 3 || unresolved[0] != "time" || unresolved[1] != "int" || unresolved[2] != "int" {
		t.Errorf("unresolved = %v, want time, int and int", unresolved)
	}
}
