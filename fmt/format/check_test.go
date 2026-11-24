package format_test

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
)

func gofmtSame(src []byte, simplify bool) bool {
	out, err := gofmt.Source("a.go", src, gofmt.Options{Simplify: simplify}, false)
	return err == nil && bytes.Equal(out, src)
}

func assertSound(t *testing.T, name string, src []byte) {
	t.Helper()
	for _, simplify := range []bool{false, true} {
		if format.GofmtClean(src, simplify) && !gofmtSame(src, simplify) {
			t.Errorf("%s: GofmtClean(simplify=%v) is true but gofmt changes the file", name, simplify)
		}
	}
}

func TestGofmtCleanCases(t *testing.T) {
	cases := []struct {
		name, src string
		want      bool
	}{
		{"formatted", "package a\n\nimport (\n\t\"fmt\"\n\t\"os\"\n)\n\ntype T struct {\n\tA    int    `json:\"a\"`\n\tLong string // c\n}\n\nfunc f() { fmt.Println(os.Args[1:]) }\n", true},
		{"syntax error", "package a\n\nfunc f() { x := := 1 }\n", false},
		{"spacing", "package a\n\nvar x = 1+2\n", false},
		{"unsorted imports", "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", false},
		{"simplify literal", "package a\n\nvar x = []T{T{}}\n", false},
		{"simplify range", "package a\n\nfunc f() {\n\tfor i, _ := range x {\n\t}\n}\n", false},
		{"comment inside spec", "package a\n\nimport (\n\t\"os\"\n\tf /* c */ \"fmt\"\n)\n", false},
		{"comment around specs", "package a\n\nimport (\n\t// c\n\t\"fmt\" // d\n\t\"os\"  /* e */\n)\n\nvar _ = fmt.Sprint\nvar _ = os.Args\n", true},
		{"empty group", "package a\n\nimport ()\n", false},
	}
	for _, c := range cases {
		if got := format.GofmtClean([]byte(c.src), true); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
		assertSound(t, c.name, []byte(c.src))
	}
}

func FuzzGofmtClean(f *testing.F) {
	f.Add([]byte(messySeed))
	f.Add([]byte(unstableFumpt))
	f.Add([]byte("package a\n\nvar x = map[string]*T{\"a\": &T{}}\n"))
	f.Fuzz(func(t *testing.T, src []byte) {
		assertSound(t, "fuzz", src)
	})
}

func TestGofmtCleanCorpus(t *testing.T) {
	root := os.Getenv("VX_CHECK_CORPUS")
	if testing.Short() || root == "" {
		t.Skip("set VX_CHECK_CORPUS to a directory of Go files")
	}
	var files, clean, proved int
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		if gofmtSame(src, true) {
			clean++
		}
		if format.GofmtClean(src, true) {
			proved++
		}
		assertSound(t, path, src)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("files=%d gofmt-clean=%d proved=%d", files, clean, proved)
}

func benchFiles(b *testing.B) [][]byte {
	b.Helper()
	root := os.Getenv("VX_CHECK_BENCH")
	if testing.Short() || root == "" {
		b.Skip("set VX_CHECK_BENCH to a directory of Go files")
	}
	var out [][]byte
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() && strings.HasSuffix(path, ".go") {
			if src, err := os.ReadFile(path); err == nil {
				out = append(out, src)
			}
		}
		return nil
	})
	return out
}

func BenchmarkGofmtClean(b *testing.B) {
	files := benchFiles(b)
	var c format.Checker
	b.ResetTimer()
	for b.Loop() {
		for _, src := range files {
			c.Clean(src, true)
		}
	}
}

func BenchmarkGoPrinterPipeline(b *testing.B) {
	files := benchFiles(b)
	b.ResetTimer()
	for b.Loop() {
		for _, src := range files {
			gofmtSame(src, true)
		}
	}
}
