package doccomment

import (
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"math/rand"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	refDirective = regexp.MustCompile(`^(//(go:|line |export |extern |[a-z0-9]+:\S)|// ?\+build )`)
	refExample   = regexp.MustCompile(`^//\s*(Unordered output|Output):`)
)

func agree(t *testing.T, b []byte) {
	t.Helper()
	if refDirective.Match(b) != isDirective(b) {
		t.Fatalf("directive %q: regexp %v hand %v", b, refDirective.Match(b), isDirective(b))
	}
	if refExample.Match(b) != isExampleOutput(b) {
		t.Fatalf("example output %q: regexp %v hand %v", b, refExample.Match(b), isExampleOutput(b))
	}
}

func TestMatchersEdgeCases(t *testing.T) {
	for _, s := range []string{
		"", "/", "//", "///", "//a:b", "//a: b", "//a:\tb", "//a:", "//:x", "//x:\t", "//A:b", "//a-b:c", "//a0:\xff", "//a:\xe2\x80\x80",
		"//+build x", "// +build x", "//  +build x", "//+build", "// +build ", "//go:build", "//go:", "//go", "//line x", "//line", "//export F",
		"//extern x", "//Output:", "// Output: x", "//\tUnordered output:x", "//Unordered output", "//\vOutput:", "//\n\rOutput:", "/*go:x*/", "/* Output: */",
		"// output:", "//OutputX:", "// Unordered output:",
	} {
		agree(t, []byte(s))
	}
}

func TestMatchersRandom(t *testing.T) {
	alphabet := []string{"/", "/", "a", "z", "0", ":", " ", "\t", "\n", "\f", "\r", "\v", "+", "build ", "go:", "line ", "export ", "extern ", "Output", "Unordered output", "A", "\xff", "é"}
	rnd := rand.New(rand.NewSource(1))
	for range 300000 {
		var sb strings.Builder
		if rnd.Intn(4) != 0 {
			sb.WriteString("//")
		}
		for range rnd.Intn(8) {
			sb.WriteString(alphabet[rnd.Intn(len(alphabet))])
		}
		agree(t, []byte(sb.String()))
	}
}

func TestMatchersAgreeOnGoroot(t *testing.T) {
	root := filepath.Join(build.Default.GOROOT, "src")
	if _, err := os.Stat(root); err != nil {
		t.Fatal("no GOROOT sources")
	}
	n := 0
	for _, sub := range []string{"go", "net", "os", "fmt"} {
		walkComments(t, filepath.Join(root, sub), &n)
	}
	if n == 0 {
		t.Fatal("no comments compared")
	}
}

func walkComments(t *testing.T, root string, n *int) {
	t.Helper()
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			t.Fatal(err)
		}
		if d.IsDir() || !strings.HasSuffix(p, ".go") || strings.Contains(p, "testdata") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(token.NewFileSet(), p, src, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			t.Fatal(err)
		}
		for _, g := range f.Comments {
			for _, c := range g.List {
				agree(t, []byte(c.Text))
				*n++
			}
		}
		return nil
	})
}
