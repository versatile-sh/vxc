package typed_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestDependencyFactsSurviveTheAnalyzerPruning(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod": "module example.com/m\n\ngo 1.26\n",
		"wrap/wrap.go": `package wrap

import "fmt"

func Logf(format string, args ...any) { fmt.Printf(format, args...) }
`,
		"old/old.go": `package old

//go:fix inline
func Old() int { return New() }

func New() int { return 1 }
`,
		"plain/plain.go": `package plain

func Plain() int { return 1 }
`,
		"use/use.go": `package use

import (
	"example.com/m/old"
	"example.com/m/plain"
	"example.com/m/wrap"
)

func Use() int {
	wrap.Logf("%d", "x")
	return old.Old() + plain.Plain()
}
`,
	}
	for name, body := range files {
		writeFile(t, filepath.Join(dir, name), body)
	}
	as, err := full.Select([]string{"printf", "inline"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./use"}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
	if err != nil || len(res.Errors) > 0 {
		t.Fatalf("run: %v %v", err, res.Errors)
	}
	var rules []string
	for _, f := range res.Findings {
		rules = append(rules, f.Rule+": "+f.Message)
	}
	slices.Sort(rules)
	if len(rules) != 2 || !strings.HasPrefix(rules[0], "inline: Call of") || !strings.HasPrefix(rules[1], "printf: ") {
		t.Fatalf("findings %q, want an inline and a printf finding from the dependencies' facts", rules)
	}
}
