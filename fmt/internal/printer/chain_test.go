package printer

import (
	"bytes"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func refWalkBinary(p *printer, e ast.NodeID) (has4, has5 bool, maxProblem int) {
	f := p.f()
	eop := p.binOp(e)
	switch eop.Precedence() {
	case 4:
		has4 = true
	case 5:
		has5 = true
	}
	b := f.BinaryExpr(e)
	if l := b.X(); f.Kind[l] == ast.KindBinaryExpr && p.binOp(l).Precedence() >= eop.Precedence() {
		h4, h5, mp := refWalkBinary(p, l)
		has4, has5, maxProblem = has4 || h4, has5 || h5, max(maxProblem, mp)
	}
	r := b.Y()
	switch f.Kind[r] {
	case ast.KindBinaryExpr:
		if p.binOp(r).Precedence() <= eop.Precedence() {
			break
		}
		h4, h5, mp := refWalkBinary(p, r)
		has4, has5, maxProblem = has4 || h4, has5 || h5, max(maxProblem, mp)
	case ast.KindStarExpr:
		if eop.String() == "/" {
			maxProblem = 5
		}
	case ast.KindUnaryExpr:
		switch eop.String() + p.binOp(r).String() {
		case "/*", "&&", "&^":
			maxProblem = 5
		case "++", "--":
			maxProblem = max(maxProblem, 4)
		}
	}
	return has4, has5, maxProblem
}

func chainSource(n int) []byte {
	return []byte("package p\nvar x = " + strings.Repeat("a +\n\t", n) + "a\n")
}

func BenchmarkBinaryChain(b *testing.B) {
	for _, n := range []int{1000, 2000, 4000, 8000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			var vp syntax.Parser
			vp.Bodies = syntax.All
			f, err := vp.Parse(chainSource(n))
			if err != nil {
				b.Fatal(err)
			}
			var pr Printer
			var buf bytes.Buffer
			b.ReportAllocs()
			for b.Loop() {
				buf.Reset()
				if ok, err := pr.Print(&buf, f); !ok || err != nil {
					b.Fatal(ok, err)
				}
			}
		})
	}
}

func TestBinaryChainWorkIsLinear(t *testing.T) {
	work := func(n int) int {
		var vp syntax.Parser
		vp.Bodies = syntax.All
		f, err := vp.Parse(chainSource(n))
		if err != nil {
			t.Fatal(err)
		}
		var pr Printer
		if ok, err := pr.Print(new(bytes.Buffer), f); !ok || err != nil {
			t.Fatal(ok, err)
		}
		return pr.src.work
	}
	small, large := work(2000), work(8000)
	if small < 2000 {
		t.Fatalf("2000 operands counted %d steps: the counter does not see the chain", small)
	}
	if ratio := float64(large) / float64(small); ratio > 4.5 {
		t.Fatalf("8000 operands took %d steps, %.1fx the %d of 2000 (linear 4x, quadratic 16x)", large, ratio, small)
	}
}

func TestWalkBinaryMatchesReference(t *testing.T) {
	roots := []string{filepath.Join(build.Default.GOROOT, "src"), os.Getenv("VX_PRINT_CORPUS")}
	if home, err := os.UserHomeDir(); err == nil {
		roots = append(roots, filepath.Join(home, ".cache", "gvl-bench", "corpus", "etcd"))
	}
	var vp syntax.Parser
	vp.Bodies = syntax.All
	var files, nodes int
	for _, root := range roots {
		if _, err := os.Stat(root); root == "" || err != nil {
			continue
		}
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if f, perr := vp.Parse(src); perr == nil && f != nil && !f.Aborted {
				files++
				nodes += checkWalkBinary(t, path, f)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if files == 0 {
		t.Fatal("no Go sources found")
	}
	t.Logf("files=%d binary expressions=%d", files, nodes)
}

func checkWalkBinary(t *testing.T, path string, f *ast.File) int {
	t.Helper()
	var s source
	s.reset(f)
	p := newPrinter(0, &s)
	var nodes int
	for id := range f.Kind {
		if f.Kind[id] != ast.KindBinaryExpr {
			continue
		}
		e := ast.NodeID(id)
		w4, w5, wm := refWalkBinary(p, e)
		for range 2 {
			g4, g5, gm := p.walkBinary(e)
			if g4 != w4 || g5 != w5 || gm != wm {
				t.Fatalf("%s node %d: got %v %v %d, want %v %v %d", path, id, g4, g5, gm, w4, w5, wm)
			}
		}
		nodes++
	}
	return nodes
}
