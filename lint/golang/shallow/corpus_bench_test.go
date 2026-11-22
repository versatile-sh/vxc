package shallow

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/golang"
)

func squeezedCorpus(b *testing.B, dir string) (texts [][]byte, size, tokens int64) {
	b.Helper()
	files, err := golang.Files(dir)
	if err != nil {
		b.Fatal(err)
	}
	var p Parser
	for _, f := range files {
		src, err := readFile(f)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), f, src, mode); err != nil {
			continue
		}
		if !p.prepare(src) {
			continue
		}
		size += int64(len(src))
		tokens += int64(p.sc.Len())
		if len(p.bodies) == 0 {
			texts = append(texts, src)
			continue
		}
		texts = append(texts, append([]byte(nil), p.squeeze(src)...))
	}
	return texts, size, tokens
}

func BenchmarkSqueezedParse(b *testing.B) {
	root := os.Getenv("VX_PARSE_CORPUS")
	if root == "" {
		b.Fatal("set VX_PARSE_CORPUS to a directory holding prometheus, kubernetes and cobra")
	}
	for _, name := range []string{"cobra", "prometheus", "kubernetes"} {
		b.Run("corpus="+name+"/engine=squeezed", func(b *testing.B) {
			texts, size, tokens := squeezedCorpus(b, filepath.Join(root, name))
			b.SetBytes(size)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				fset := token.NewFileSet()
				for _, src := range texts {
					if _, err := parser.ParseFile(fset, "a.go", src, mode); err != nil {
						b.Fatal(err)
					}
				}
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(tokens), "ns/token")
		})
	}
}
