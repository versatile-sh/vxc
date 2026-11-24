package adrref_test

import (
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/adrref"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func BenchmarkCheckStore(b *testing.B) {
	var trees []shallow.Tree
	dirs := []string{"net/http", "go/types", "runtime", "cmd/go/internal/work"}
	for _, dir := range dirs {
		files, _ := filepath.Glob(filepath.Join(build.Default.GOROOT, "src", dir, "*.go"))
		for _, f := range files {
			src, err := os.ReadFile(f)
			if err != nil {
				b.Fatal(err)
			}
			var p syntax.Parser
			s, err := p.Parse(src)
			if err != nil {
				continue
			}
			trees = append(trees, shallow.NewTree(port.File{Src: src}, s, 1, true, &shallow.Resolution{}))
		}
	}
	report := func(token.Pos, string, ...any) {}
	b.ReportAllocs()
	for b.Loop() {
		for _, t := range trees {
			adrref.Rule{}.CheckStore(t, report)
		}
	}
}
