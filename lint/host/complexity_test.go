package host_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/host"
)

func countFindings(t *testing.T, a *analysis.Analyzer, src string) int {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "a.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	pass := &analysis.Pass{
		Analyzer: a,
		Fset:     fset,
		Files:    []*ast.File{f},
		ResultOf: map[*analysis.Analyzer]any{inspect.Analyzer: inspector.New([]*ast.File{f})},
		Report:   func(analysis.Diagnostic) { n++ },
	}
	if _, err := a.Run(pass); err != nil {
		t.Fatal(err)
	}
	return n
}

func complexFunc(blocks int) string {
	var b strings.Builder
	b.WriteString("package m\n\nfunc F(a, b, c int) int {\n\tx := 0\n")
	for i := range blocks {
		fmt.Fprintf(&b, "\tif a > %d && b < %d || c == %d {\n\t\tx += a*%d + b*%d - c/%d\n\t} else {\n\t\tx -= b%%%d + a*c\n\t}\n", i, i*3+1, i*7, i, i+2, i+1, i+5)
	}
	b.WriteString("\treturn x\n}\n")
	return b.String()
}

func flatIfs(n int) string {
	return "package m\n\nfunc F(a int) int {\n\tx := 0\n" + strings.Repeat("\tif a > 0 {\n\t\tx++\n\t}\n", n) + "\treturn x\n}\n"
}

func bigInterface(methods int) string {
	return "package m\n\ntype I interface {\n" + strings.Repeat("\tM()\n", methods) + "}\n"
}

func TestComplexityLintersKeepTheirSettingsApartAcrossConcurrentRuns(t *testing.T) {
	cases := []struct {
		linter, src string
		strict      map[string]any
		lax         map[string]any
	}{
		{"cyclop", flatIfs(11), map[string]any{"max-complexity": 11}, map[string]any{"max-complexity": 12}},
		{"maintidx", complexFunc(25), map[string]any{"under": 20}, map[string]any{"under": 10}},
		{"interfacebloat", bigInterface(11), map[string]any{"max": 10}, map[string]any{"max": 11}},
	}
	for _, c := range cases {
		t.Run(c.linter, func(t *testing.T) {
			i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == c.linter })
			var wg sync.WaitGroup
			for n := range 16 {
				settings, want := c.strict, 1
				if n%2 == 1 {
					settings, want = c.lax, 0
				}
				a, err := host.Linters[i].Configure(settings)
				if err != nil {
					t.Fatal(err)
				}
				wg.Go(func() {
					for range 4 {
						if got := countFindings(t, a, c.src); got != want {
							t.Errorf("%s with %v: %d findings, want %d", c.linter, settings, got, want)
						}
					}
				})
			}
			wg.Wait()
		})
	}
}
