package shallow

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
)

func at(fset *token.FileSet, p token.Pos) string {
	pos := fset.Position(p)
	return fmt.Sprintf("%d:%d", pos.Line, pos.Column)
}

func comments(fset *token.FileSet, f *ast.File) []string {
	var out []string
	for _, g := range f.Comments {
		for _, c := range g.List {
			out = append(out, fmt.Sprintf("%s %q", at(fset, c.Pos()), c.Text))
		}
		out = append(out, fmt.Sprintf("group %s %s", at(fset, g.Pos()), at(fset, g.End())))
	}
	return out
}

var none = func(*ast.File) port.Need { return port.Need{} }

func equivalent(t *testing.T, name string, src []byte) bool {
	t.Helper()
	var p Parser
	fullSet, gotSet := token.NewFileSet(), token.NewFileSet()
	full, ferr := parser.ParseFile(fullSet, name, src, mode)
	got, _, err := p.Parse(gotSet, name, src, none)
	if (ferr == nil) != (err == nil) {
		t.Errorf("%s: full parse error %v, shallow %v", name, ferr, err)
		return false
	}
	if ferr != nil {
		return true
	}
	if a, b := comments(fullSet, full), comments(gotSet, got); !slices.Equal(a, b) {
		t.Errorf("%s: comments differ\nfull:    %q\nshallow: %q", name, a, b)
		return false
	}
	if a, b := shell(fullSet, full), shell(gotSet, got); !slices.Equal(a, b) {
		t.Errorf("%s: tree differs\nfull:    %q\nshallow: %q", name, a, b)
		return false
	}
	return true
}

func shell(fset *token.FileSet, f *ast.File) []string {
	var out []string
	bodies := map[*ast.BlockStmt]bool{}
	ast.Inspect(f, func(m ast.Node) bool {
		switch n := m.(type) {
		case *ast.FuncDecl:
			bodies[n.Body] = true
		case *ast.FuncLit:
			bodies[n.Body] = true
		}
		return true
	})
	ast.Inspect(f, func(m ast.Node) bool {
		if m == nil {
			return true
		}
		if b, ok := m.(*ast.BlockStmt); ok && b.Lbrace.IsValid() && bodies[b] {
			out = append(out, fmt.Sprintf("body %s %s", at(fset, b.Lbrace), at(fset, b.Rbrace)))
			return false
		}
		out = append(out, fmt.Sprintf("%T %s %s", m, at(fset, m.Pos()), at(fset, m.End())))
		return true
	})
	return out
}

var unformatted = map[string]string{
	"semicolons":  "package p\n\nfunc F() { x := 1; /* a */ y := 2; // b\n\t_, _ = x, y }\n",
	"joinedblock": "package p\n\nfunc F() {\n\tx := 1 /* a\n\tb */ y := 2\n\t/* c */\n}\n",
	"packed":      "package p\nfunc F(){x:=1/*a*/;_=x//b\n}\nfunc G(){}//c\n",
}

func TestShallowTreeMatchesFullTree(t *testing.T) {
	files, err := globFiles("testdata/*.go")
	if err != nil || len(files) < 20 {
		t.Fatalf("testdata: %d files, %v", len(files), err)
	}
	sources := map[string]string{}
	for _, f := range files {
		sources[f] = string(fixture(t, f))
	}
	for name, src := range unformatted {
		sources[name] = src
	}
	for name, src := range sources {
		t.Run(name, func(t *testing.T) {
			equivalent(t, name, []byte(src))
			equivalent(t, name+" CRLF", []byte(strings.ReplaceAll(src, "\n", "\r\n")))
		})
	}
}

func TestBodiesAreEmpty(t *testing.T) {
	var p Parser
	f, _, err := p.Parse(token.NewFileSet(), "a.go", fixture(t, "testdata/trailing.go"), none)
	if err != nil {
		t.Fatal(err)
	}
	b := f.Decls[0].(*ast.FuncDecl).Body
	if len(b.List) != 0 || !b.Lbrace.IsValid() || !b.Rbrace.IsValid() {
		t.Fatalf("body = %+v, want empty with both braces", b)
	}
}

func TestLineDirectivesKeepTheirPositions(t *testing.T) {
	for name, src := range map[string]string{
		"line directive":  "package p\n\n//line x.go:10\nfunc F() {\n\tg()\n}\n",
		"block directive": "package p\n\nfunc F() {\n\t/*line x.go:10*/ g()\n}\n",
	} {
		t.Run(name, func(t *testing.T) { equivalent(t, "a.go", []byte(src)) })
	}
}

func TestFallsBackToTheFullParser(t *testing.T) {
	cases := map[string]string{
		"scanner error": "package p\n\nfunc F() {\n\ts := \"a\n}\n",
		"unbalanced":    "package p\n\nfunc F() {\n\tg()\n",
		"extra closer":  "package p\n\n}\nfunc F() {}\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			var p Parser
			if p.prepare([]byte(src)) && len(p.bodies) > 0 {
				t.Fatalf("prepare accepted %q", src)
			}
			equivalent(t, "a.go", []byte(src))
		})
	}
}

func TestBodyIsKeptWhenARuleNeedsIt(t *testing.T) {
	src := []byte("package p\n\nimport \"time\"\n\nfunc F() {\n\t_ = time.Now()\n}\n")
	use := port.Use{Qualifier: "time", Match: func(n []byte) bool { return string(n) == "Now" }}
	var p Parser
	f, _, err := p.Parse(token.NewFileSet(), "a.go", src, func(*ast.File) port.Need { return port.Need{Uses: []port.Use{use}} })
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Decls[1].(*ast.FuncDecl).Body.List) != 1 {
		t.Fatal("the body was skipped although time.Now is used")
	}
}

func TestNeedsBodies(t *testing.T) {
	sel := func(names ...string) func([]byte) bool {
		return func(n []byte) bool { return slices.Contains(names, string(n)) }
	}
	time := port.Use{Qualifier: "time", Match: sel("Now", "Since")}
	dot := port.Use{Match: sel("Getenv")}
	cases := []struct {
		name string
		body string
		need port.Need
		want bool
	}{
		{"no uses", "g(time.Now())", port.Need{}, false},
		{"all", "g()", port.Need{All: true}, true},
		{"selector", "_ = time.Now()", port.Need{Uses: []port.Use{time}}, true},
		{"other selector", "_ = time.Second", port.Need{Uses: []port.Use{time}}, false},
		{"other qualifier", "_ = clock.Now()", port.Need{Uses: []port.Use{time}}, false},
		{"comment between", "_ = time /* a */ . /* b */ Now()", port.Need{Uses: []port.Use{time}}, true},
		{"newline after dot", "_ = time.\n\tSince(t)", port.Need{Uses: []port.Use{time}}, true},
		{"dot import", "_ = Getenv(\"A\")", port.Need{Uses: []port.Use{dot}}, true},
		{"dot import other", "_ = Setenv(\"A\")", port.Need{Uses: []port.Use{dot}}, false},
		{"in a string", "_ = \"time.Now\"", port.Need{Uses: []port.Use{time}}, false},
		{"in a comment", "// time.Now\n_ = 1", port.Need{Uses: []port.Use{time}}, false},
		{"last token", "_ = time", port.Need{Uses: []port.Use{time}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var p Parser
			src := []byte("package p\n\nfunc F() {\n" + c.body + "\n}\n")
			if !p.prepare(src) || len(p.bodies) != 1 {
				t.Fatalf("prepare failed on %q", src)
			}
			if got := p.needsBodies(c.need); got != c.want {
				t.Fatalf("needsBodies = %t, want %t", got, c.want)
			}
		})
	}
}

func TestBodyDetection(t *testing.T) {
	cases := map[string]int{
		"package p\n": 0,
		"package p\n\nfunc F() {}\nfunc G() {}\n":           2,
		"package p\n\nfunc F()\n":                           0,
		"package p\n\nvar f = func() {}\n":                  1,
		"package p\n\ntype F func()\n\nfunc G() {}\n":       1,
		"package p\n\nfunc F() struct{} {\n}\n":             1,
		"package p\n\nfunc F(a interface{ M() }) {\n}\n":    1,
		"package p\n\nfunc F[T ~[]struct{}](x T) {\n}\n":    1,
		"package p\n\nvar (\n\ta = 1\n)\n\nfunc F() {\n}\n": 1,
	}
	for src, want := range cases {
		var p Parser
		if !p.prepare([]byte(src)) || len(p.bodies) != want {
			t.Errorf("%q: bodies = %d, want %d", src, len(p.bodies), want)
		}
	}
}

func TestEverySourceFileOfThisModuleKeepsItsShape(t *testing.T) {
	var files []string
	for _, pattern := range []string{"../../*.go", "../../*/*.go", "../../*/*/*.go", "../../*/*/*/*.go"} {
		m, err := globFiles(pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, m...)
	}
	if len(files) < 50 {
		t.Fatalf("only %d files found", len(files))
	}
	for _, f := range files {
		src, err := readFile(f)
		if err != nil {
			t.Fatal(err)
		}
		equivalent(t, strings.TrimPrefix(f, "../../"), src)
	}
}
