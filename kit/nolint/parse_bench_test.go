package nolint

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

func benchSrc(b *testing.B, path string) []byte {
	b.Helper()
	src, err := os.ReadFile(path)
	if err != nil {
		b.Fatal(err)
	}
	s := string(src)
	i := strings.Index(s, "\nfunc ")
	s = s[:i] + "\n//nolint:forbid-call\n" + s[i+1:]
	return []byte(s)
}

func benchParse(b *testing.B, path string) {
	b.Helper()
	src := benchSrc(b, path)
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	var fsets []*token.FileSet
	var files []*ast.File
	for i := 0; i < 64; i++ {
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "x.go", src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			b.Fatal(err)
		}
		fsets, files = append(fsets, fset), append(files, f)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		Parse(fsets[i%64], files[i%64])
	}
}

func BenchmarkParseURL(b *testing.B)  { benchParse(b, build.Default.GOROOT+"/src/net/url/url.go") }
func BenchmarkParseScan(b *testing.B) { benchParse(b, build.Default.GOROOT+"/src/bufio/scan.go") }
func BenchmarkParseBuilder(b *testing.B) {
	benchParse(b, build.Default.GOROOT+"/src/strings/builder.go")
}

func BenchmarkRelevant(b *testing.B) {
	src := benchSrc(b, build.Default.GOROOT+"/src/net/url/url.go")
	run := func(string) bool { return true }
	b.SetBytes(int64(len(src)))
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		Relevant(src, run)
	}
}
