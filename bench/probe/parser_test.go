package probe

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func BenchmarkParse(b *testing.B) {
	root := os.Getenv("VX_PARSER_CORPUS")
	if root == "" {
		b.Fatal("set VX_PARSER_CORPUS to a directory holding the pinned corpora")
	}
	name := os.Getenv("VX_PARSER_BENCH")
	if name == "" {
		name = "prometheus"
	}
	files, err := GoFiles(filepath.Join(root, name))
	if err != nil {
		b.Fatal(err)
	}
	srcs, size, err := ReadSources(files)
	if err != nil {
		b.Fatal(err)
	}
	for _, engine := range ParseEngines {
		b.Run(string(engine), func(b *testing.B) {
			workers := runtime.GOMAXPROCS(0)
			ParsePass(srcs, engine, workers)
			runtime.GC()
			b.SetBytes(size)
			b.ReportAllocs()
			gc := ReadGC()
			for b.Loop() {
				ParsePass(srcs, engine, workers)
			}
			d := ReadGC().Sub(gc)
			b.ReportMetric(float64(d.AllocObjects)/float64(b.N)/float64(len(srcs)), "allocs/file")
			b.ReportMetric(100*d.Share(), "gc-%")
		})
	}
}
