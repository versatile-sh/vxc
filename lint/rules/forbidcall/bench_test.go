package forbidcall_test

import (
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
	"github.com/versatile-sh/vxc/parser/syntax"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

type item struct {
	pf port.File
	s  *vx.File
}

func trees(b *testing.B) []item {
	b.Helper()
	var out []item
	for _, dir := range []string{"net/http", "go/types", "cmd/go/internal/work", "text/template", "os/exec", "testing", "cmd/compile/internal/ssa"} {
		files, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", dir, "*.go"))
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				b.Fatal(err)
			}
			p := syntax.Parser{Bodies: syntax.All}
			s, err := p.Parse(src)
			if err != nil {
				continue
			}
			s2 := *s
			out = append(out, item{port.File{Src: src, Path: f, Test: strings.HasSuffix(f, "_test.go")}, &s2})
		}
	}
	return out
}

func BenchmarkPlanVisit(b *testing.B) {
	ts := trees(b)
	r := forbidcall.Rule{}
	v := r.Visitor()
	kinds := r.Kinds()
	res := &shallow.Resolution{}
	n, visited := 0, 0
	report := func(token.Pos, string, ...any) { n++ }
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n, visited = 0, 0
		for _, it := range ts {
			res.Reset()
			t := shallow.NewTree(it.pf, it.s, 1, true, res)
			visit, _ := v.Plan(t, report)
			if visit {
				visited++
				for id, k := range t.Store.Kind {
					if kinds.Has(k) {
						v.Visit(vx.NodeID(id))
					}
				}
			}
		}
	}
	b.ReportMetric(float64(len(ts)), "files")
	b.ReportMetric(float64(visited), "visited-files")
	b.ReportMetric(float64(n), "findings")
}

func BenchmarkPlanOnly(b *testing.B) {
	ts := trees(b)
	v := forbidcall.Rule{}.Visitor()
	res := &shallow.Resolution{}
	report := func(token.Pos, string, ...any) {}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, it := range ts {
			res.Reset()
			t := shallow.NewTree(it.pf, it.s, 1, true, res)
			v.Plan(t, report)
		}
	}
}
