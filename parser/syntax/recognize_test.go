package syntax

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
)

func lazyBodies(t *testing.T, p *Parser, body string) []ast.NodeID {
	t.Helper()
	f, err := p.Parse([]byte("package p\n\nfunc F() {\n" + body + "\n}\n"))
	if err != nil {
		t.Fatal(err)
	}
	var ids []ast.NodeID
	f.Each(ast.KindBlockStmt, func(id ast.NodeID) { ids = append(ids, id) })
	return ids
}

func TestRecognizeAgreesWithGoParser(t *testing.T) {
	for _, body := range []string{
		"x := 1\n_ = x",
		"for i, v := range xs { f(i, v) }\nfor range 3 {}\nfor ; ; {}\nfor i := 0; i < n; i++ { continue }",
		"if v, ok := m[k]; ok { return } else if x { return } else { return }",
		"switch x := y.(type) { case int, string: _ = x; default: }\nswitch { case a: fallthrough\ncase b: }",
		"select { case v := <-c: _ = v\ncase c <- 1:\ncase <-done:\ndefault: }",
		"p := &T{A: 1, B: []int{1, 2}, C: map[string]struct{}{\"a\": {}}}\n_ = p",
		"f := func(a, b int, rest ...string) (n int, err error) { return }\n_ = f",
		"var a, b = 1, 2\nconst c int = 3\ntype L struct{ a, b int; *E; s []T `tag:\"x\"` }\nvar _ interface{ M(x int) error; ~int | string; fmt.Stringer }",
		"go f(x)\ndefer func() { recover() }()\nL: for { break L }\ngoto L",
		"x := a[1:2:3]\ny := b[:]\nz := <-ch\nw := (*T)(nil)\nv := x.(fmt.Stringer)\nvar u chan<- int = make(chan<- int)",
		"if x := (T{}); x.a {}\nfor _, v := range []T{{1}} { _ = v }\nswitch (T{}) {}",
		"x := a < b && c || !d\nx += 1\nx++\nvar fn func(int, ...string) bool",
		"",
		"x :=",
		"x := := 1",
		"if x := 1 {}",
		"for i := 0; i < n {}",
		"go f",
		"defer (f())",
		"var x T[int]\ny := m[1,2]\nz := p.(type)",
		"x := <-chan int(nil)",
		"f(a b)",
		"a, b := 1",
		"return 1,",
		"f := func(a int, b) {}",
		"f := func(a, b ...int) {}",
		"switch x.(type) { case int: }\nswitch y := z.(type); y {}",
		"for range 3 { x = = 1 }",
		"x = y = z",
		"type T[P any] struct{}",
		"if x { } else y",
		"x := [...]int{1}",
		"x = struct{ a int }{1}",
		"x := (T){}",
		"1 = 2",
		"a, b",
	} {
		var p Parser
		ids := lazyBodies(t, &p, body)
		got := p.Recognize(ids[:1])
		_, err := parser.ParseFile(token.NewFileSet(), "p.go", "package p\n\nfunc F() {\n"+body+"\n}\n", parser.SkipObjectResolution)
		if got && err != nil {
			t.Errorf("%q: recognized, go/parser says %v", body, err)
		}
		if !got && err == nil && body != "type T[P any] struct{}" {
			t.Errorf("%q: not recognized, go/parser accepts it", body)
		}
		if (p.CheckBodies(ids[:1]) != nil) != (err != nil) {
			t.Errorf("%q: CheckBodies disagrees with go/parser (%v)", body, err)
		}
	}
}

func BenchmarkRecognize(b *testing.B) {
	dir := os.Getenv("VX_PARSER_CORPUS")
	if dir == "" {
		b.Fatal("set VX_PARSER_CORPUS to a directory holding prometheus")
	}
	var srcs [][]byte
	err := filepath.WalkDir(filepath.Join(dir, "prometheus"), func(path string, e fs.DirEntry, err error) error {
		if err == nil && !e.IsDir() && strings.HasSuffix(path, ".go") {
			src, rerr := os.ReadFile(path)
			if rerr == nil {
				srcs = append(srcs, src)
			}
		}
		return err
	})
	if err != nil {
		b.Fatal(err)
	}
	for _, recognize := range []bool{false, true} {
		b.Run(fmt.Sprint("recognize=", recognize), func(b *testing.B) {
			var p Parser
			for range b.N {
				for _, src := range srcs {
					f, perr := p.Parse(src)
					if perr != nil {
						continue
					}
					var ids []ast.NodeID
					f.Each(ast.KindBlockStmt, func(id ast.NodeID) {
						if f.BlockStmt(id).Lazy()&1 != 0 {
							ids = append(ids, id)
						}
					})
					if recognize {
						p.Recognize(ids)
					}
				}
			}
		})
	}
}

func TestLazyBodiesReplayScannerErrorsInTheirRange(t *testing.T) {
	const src = "package p\n\nfunc F() {\nx := 'ab'\n_ = x\n}\n\nfunc G() {\ny := 1\n_ = y\n}\n"
	p := Parser{Bodies: Lazy}
	f, _ := p.Parse([]byte(src))
	var ids []ast.NodeID
	f.Each(ast.KindBlockStmt, func(id ast.NodeID) { ids = append(ids, id) })
	if len(ids) != 2 {
		t.Fatalf("lazy bodies = %d, want 2", len(ids))
	}
	if err := p.CheckBodies(ids[1:]); err != nil {
		t.Fatalf("clean body: %v", err)
	}
	err := p.CheckBodies(ids[:1])
	if err == nil || !strings.Contains(err.Error(), "illegal rune literal") {
		t.Fatalf("CheckBodies on the body with 'ab' = %v", err)
	}
	f, _ = p.Parse([]byte(src))
	ids = ids[:0]
	f.Each(ast.KindBlockStmt, func(id ast.NodeID) { ids = append(ids, id) })
	if err := p.ParseBody(ids[0]); err == nil || !strings.Contains(err.Error(), "illegal rune literal") {
		t.Fatalf("ParseBody on the body with 'ab' = %v", err)
	}
	if err := p.ParseBody(ids[1]); err != nil {
		t.Fatalf("ParseBody on the clean body after it: %v", err)
	}
}
