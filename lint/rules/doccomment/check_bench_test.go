package doccomment_test

import (
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/doccomment"
	"github.com/versatile-sh/vxc/parser/syntax"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

type item struct {
	pf port.File
	s  *vx.File
}

func BenchmarkCheckStore(b *testing.B) {
	var ts []item
	for _, dir := range []string{"net/http", "go/types", "cmd/go/internal/work", "text/template", "os/exec", "testing", "cmd/compile/internal/ssa"} {
		files, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", dir, "*.go"))
		for _, f := range files {
			src, _ := os.ReadFile(f)
			p := syntax.Parser{Bodies: syntax.All}
			s, err := p.Parse(src)
			if err != nil {
				continue
			}
			ts = append(ts, item{port.File{Src: src, Path: f, Test: strings.HasSuffix(f, "_test.go")}, s})
		}
	}
	n := 0
	report := func(token.Pos, string, ...any) { n++ }
	res := &shallow.Resolution{}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		n = 0
		for _, it := range ts {
			res.Reset()
			doccomment.Rule{}.CheckStore(shallow.NewTree(it.pf, it.s, 1, true, res), report)
		}
	}
	b.ReportMetric(float64(len(ts)), "files")
	b.ReportMetric(float64(n), "findings")
}
