package hotpath_test

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/hotpath"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

const src = `package p

type T struct{}

func (*T) Run(xs []int) {
	for i := range xs {
		mark("loop")
		if i > 2 {
			mark("once")
			break
		}
		switch i {
		case 0:
			mark("case")
			break
		}
	}
	for i := 0; i < 3; i++ {
		go func() { mark("lit") }()
	}
	mark("outside")
}

func plain() {
	for {
		mark("ret")
		return
	}
}

func mark(string) {}
`

func tree(t *testing.T, pkg string) shallow.Tree {
	t.Helper()
	f, err := parser.ParseFile(token.NewFileSet(), "p.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	return shallow.FromAST(port.File{AST: f, Src: []byte(src), Path: "p.go", PkgPath: pkg})
}

func calls(t *testing.T, tr shallow.Tree) map[string]vx.NodeID {
	t.Helper()
	st := tr.Store
	out := map[string]vx.NodeID{}
	for id, k := range st.Kind {
		if k != vx.KindCallExpr {
			continue
		}
		c := st.CallExpr(vx.NodeID(id))
		args := c.Args()
		if len(args) == 1 && st.Kind[args[0]] == vx.KindBasicLit {
			out[strings.Trim(string(tr.Text(st.BasicLit(args[0]).Tok())), `"`)] = vx.NodeID(id)
		}
	}
	return out
}

func TestLoopsAndExits(t *testing.T) {
	tr := tree(t, "example.com/p")
	byName := calls(t, tr)
	for name, want := range map[string][2]bool{
		"loop": {true, false}, "once": {true, true}, "case": {true, false}, "lit": {false, false}, "outside": {false, false}, "ret": {true, true},
	} {
		id, ok := byName[name]
		if !ok {
			t.Fatalf("no call %q", name)
		}
		if got := hotpath.InLoop(tr.Store, id); got != want[0] {
			t.Errorf("%s: InLoop = %v, want %v", name, got, want[0])
		}
		if got := hotpath.Leaves(tr.Store, id); got != want[1] {
			t.Errorf("%s: Leaves = %v, want %v", name, got, want[1])
		}
	}
}

func TestHotListMatchesPackagesFunctionsAndMethods(t *testing.T) {
	for _, tc := range []struct {
		pkg   string
		hot   []string
		run   string
		plain string
	}{
		{"example.com/p", []string{"example.com/p"}, "T.Run", "plain"},
		{"example.com/p", []string{"example.com/p.T.Run"}, "T.Run", ""},
		{"example.com/p", []string{"example.com/p.plain"}, "", "plain"},
		{"gopkg.in/yaml.v3", []string{"gopkg.in/yaml.v3"}, "T.Run", "plain"},
		{"gopkg.in/yaml.v3", []string{"gopkg.in/yaml.v3.plain"}, "", "plain"},
		{"example.com/p", []string{"example.com/pp", "example.com/p/q"}, "", ""},
	} {
		l, err := hotpath.NewList(tc.hot)
		if err != nil {
			t.Fatal(err)
		}
		tr := tree(t, tc.pkg)
		byName := calls(t, tr)
		if got := l.Name(tr, byName["loop"]); got != tc.run {
			t.Errorf("%s %v: method = %q, want %q", tc.pkg, tc.hot, got, tc.run)
		}
		if got := l.Name(tr, byName["ret"]); got != tc.plain {
			t.Errorf("%s %v: func = %q, want %q", tc.pkg, tc.hot, got, tc.plain)
		}
	}
	if _, err := hotpath.NewList([]string{""}); err == nil {
		t.Error("an empty entry must fail")
	}
}

func TestStartReachesTheFirstToken(t *testing.T) {
	const code = "package p\n\nfunc f(x any, a, b int) {\n\t_ = x.(int)\n\t_ = a + b\n\t_ = []int{1}[0]\n\t_ = (a)\n}\n"
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", code, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	tr := shallow.FromAST(port.File{AST: f, Src: []byte(code), Path: "p.go", PkgPath: "p"})
	st := tr.Store
	for _, tc := range []struct {
		rhs  string
		kind vx.Kind
	}{
		{"x.(int)", vx.KindTypeAssertExpr},
		{"a + b", vx.KindBinaryExpr},
		{"[]int{1}[0]", vx.KindIndexExpr},
	} {
		found := false
		for id, k := range st.Kind {
			if k != tc.kind {
				continue
			}
			found = true
			pos := hotpath.Start(tr, vx.NodeID(id))
			if got := fset.Position(pos).Column; got != 6 {
				t.Errorf("%s: Start column = %d, want 6", tc.rhs, got)
			}
		}
		if !found {
			t.Fatalf("no %s node", tc.rhs)
		}
	}
}
