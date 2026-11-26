package forbidcall_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules/forbidcall"
)

func TestAssumedImportNamesMatchGolangciLint(t *testing.T) {
	src, err := os.ReadFile("testdata/assumedname/use.go.txt")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("testdata/assumedname/golangci-lint-2.15.0.txt")
	if err != nil {
		t.Fatal(err)
	}
	rule, err := forbidcall.Rule{}.Configure(forbidcall.Options{Patterns: []forbidcall.Pattern{{Match: `^yaml\.Marshal$`}, {Match: `^isatty\.IsTerminal$`}}})
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "use.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	var got strings.Builder
	rule.Check(port.File{AST: f, Src: src, Path: "use.go", PkgPath: "example.com/fb", Module: "example.com/fb"}, func(pos token.Pos, format string, args ...any) {
		p := fset.Position(pos)
		fmt.Fprintf(&got, "use.go:%d:%d: %s (forbidigo)\n", p.Line, p.Column, fmt.Sprintf(format, args...))
	})
	if got.String() != string(want) {
		t.Fatalf("got:\n%swant:\n%s", got.String(), want)
	}
}
