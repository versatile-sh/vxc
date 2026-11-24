package scan

import (
	"go/build"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func benchSources(b *testing.B) (srcs [][]byte, size int) {
	b.Helper()
	root := filepath.Join(build.Default.GOROOT, "src")
	if dir := os.Getenv("VX_SCAN_CORPUS"); dir != "" {
		root = filepath.Join(dir, "prometheus")
	}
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
	return srcs, size
}

func BenchmarkScanCustom(b *testing.B) {
	srcs, size := benchSources(b)
	var s Scanner
	for _, src := range srcs {
		_ = s.Scan(src)
	}
	tokens := 0
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		tokens = 0
		for _, src := range srcs {
			_ = s.Scan(src)
			tokens += s.Len()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(tokens), "ns/token")
	b.ReportMetric(float64(tokens), "tokens/op")
}

func BenchmarkScanStd(b *testing.B) {
	srcs, size := benchSources(b)
	tokens := 0
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		tokens = 0
		fset := token.NewFileSet()
		for _, src := range srcs {
			file := fset.AddFile("", -1, len(src))
			var s scanner.Scanner
			s.Init(file, src, nil, scanner.ScanComments)
			for {
				tokens++
				if _, tok, _ := s.Scan(); tok == token.EOF {
					break
				}
			}
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(tokens), "ns/token")
}

func BenchmarkScanHex(b *testing.B) {
	var sb strings.Builder
	sb.WriteString("package p\n\nvar table = []byte{\n")
	for i := 0; i < 20000; i++ {
		sb.WriteString("\t0x0a, 0x1B, 0xfF, 0x00, 0x7e, 0xC3, 0x2a, 0x9d,\n")
	}
	sb.WriteString("}\n")
	src := []byte(sb.String())
	var s Scanner
	_ = s.Scan(src)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for b.Loop() {
		_ = s.Scan(src)
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(s.Len()), "ns/token")
}

func BenchmarkScanShapes(b *testing.B) {
	shapes := map[string]string{
		"ident":    "abcde ",
		"selector": "ab.cd(",
		"line":     "\tfoo := bar(x, y)\n",
		"keyword":  "return ",
		"hex":      "0x1f, ",
	}
	for name, unit := range shapes {
		b.Run(name, func(b *testing.B) {
			src := []byte("package p\n" + strings.Repeat(unit, 200000))
			var s Scanner
			_ = s.Scan(src)
			b.ReportAllocs()
			for b.Loop() {
				_ = s.Scan(src)
			}
			b.ReportMetric(float64(s.Len()), "tokens/op")
		})
	}
}
