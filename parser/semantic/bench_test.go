package semantic

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

func BenchmarkResolve(b *testing.B) {
	root := filepath.Join(build.Default.GOROOT, "src", "go")
	if dir := os.Getenv("VX_PARSER_CORPUS"); dir != "" {
		root = filepath.Join(dir, "prometheus")
	}
	var files []*ast.File
	idents := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		p := &syntax.Parser{Bodies: syntax.All}
		if f, err := p.Parse(src); err == nil {
			files = append(files, f)
			f.Each(ast.KindIdent, func(ast.NodeID) { idents++ })
		}
		return nil
	})
	if err != nil || len(files) == 0 {
		b.Fatalf("no files under %s: %v", root, err)
	}
	var r Resolver
	var info Info
	for _, f := range files {
		r.Resolve(f, &info)
	}
	b.ReportAllocs()
	for b.Loop() {
		for _, f := range files {
			r.Resolve(f, &info)
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(idents), "ns/ident")
}
