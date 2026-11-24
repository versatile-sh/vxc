package syntax

import (
	"go/build"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	root := filepath.Join(build.Default.GOROOT, "src", "go")
	if dir := os.Getenv("VX_PARSER_CORPUS"); dir != "" {
		root = filepath.Join(dir, "prometheus")
	}
	var srcs [][]byte
	size := 0
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		srcs = append(srcs, src)
		size += len(src)
		return err
	})
	if err != nil || len(srcs) == 0 {
		b.Fatalf("no sources under %s: %v", root, err)
	}
	for name, bodies := range map[string]Bodies{"Lazy": Lazy, "All": All} {
		b.Run(name, func(b *testing.B) {
			p := &Parser{Bodies: bodies}
			for _, src := range srcs {
				_, _ = p.Parse(src)
			}
			b.SetBytes(int64(size))
			b.ReportAllocs()
			for b.Loop() {
				for _, src := range srcs {
					_, _ = p.Parse(src)
				}
			}
		})
	}
}

func BenchmarkParseFresh(b *testing.B) {
	big := []byte("package m\n\nvar Table = []int{" + strings.Repeat("0,", 1<<20) + "}\n")
	for name, bodies := range map[string]Bodies{"Lazy": Lazy, "All": All} {
		b.Run(name, func(b *testing.B) {
			b.SetBytes(int64(len(big)))
			b.ReportAllocs()
			for b.Loop() {
				p := &Parser{Bodies: bodies}
				_, _ = p.Parse(big)
			}
		})
	}
}
