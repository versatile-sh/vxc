package typed

import (
	"go/ast"
	goimporter "go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/full"
)

func check(t *testing.T, src string) ([]*ast.File, *types.Info) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}}
	if _, err := (&types.Config{Importer: goimporter.Default()}).Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	return []*ast.File{f}, info
}

func names(as []*analysis.Analyzer) []string {
	out := make([]string, 0, len(as))
	for _, a := range as {
		out = append(out, a.Name)
	}
	slices.Sort(out)
	return out
}

func factRun(t *testing.T, reporters ...string) *node {
	t.Helper()
	as, err := full.Select([]string{"printf", "inline", "SA5012"})
	if err != nil {
		t.Fatal(err)
	}
	var run []*analysis.Analyzer
	for _, a := range as {
		run = append(run, a.Analyzer)
	}
	n := &node{run: closure(run), reports: map[*analysis.Analyzer]bool{}}
	for _, a := range n.run {
		if slices.Contains(reporters, a.Name) {
			n.reports[a] = true
		}
	}
	return n
}

func TestPruneRunDropsFactSourcesThePackageCannotFeed(t *testing.T) {
	syntax, info := check(t, "package p\n\nfunc Opt(xs ...string) {}\n\nfunc Err() error { return nil }\n")
	n := factRun(t)
	got := names(n.pruneRun(syntax, info))
	for _, dropped := range []string{"printf", "inline", "typeindex"} {
		if slices.Contains(got, dropped) {
			t.Errorf("%s kept for a package with no print wrapper and no directive: %v", dropped, got)
		}
	}
	for _, kept := range []string{"inspect", "ctrlflow", "buildir"} {
		if !slices.Contains(got, kept) {
			t.Errorf("%s dropped though a fact analyzer needs it: %v", kept, got)
		}
	}
}

func TestPruneRunKeepsWhatCanExportAFact(t *testing.T) {
	for _, c := range []struct {
		name, src, keep string
	}{
		{"any variadic", "package p\n\nfunc Logf(format string, args ...any) {}\n", "printf"},
		{"empty interface variadic", "package p\n\nfunc Logf(format string, args ...interface{}) {}\n", "printf"},
		{"variadic method", "package p\n\ntype L interface{ Logf(f string, a ...any) }\n", "printf"},
		{"function directive", "package p\n\n//go:fix inline\nfunc Old() { New() }\n\nfunc New() {}\n", "inline"},
		{"alias directive", "package p\n\n//go:fix inline\ntype A = int\n", "inline"},
		{"spec directive", "package p\n\nconst (\n\t//go:fix inline\n\tOld = New\n\tNew = 1\n)\n", "inline"},
	} {
		syntax, info := check(t, c.src)
		if got := names(factRun(t).pruneRun(syntax, info)); !slices.Contains(got, c.keep) {
			t.Errorf("%s: %s dropped: %v", c.name, c.keep, got)
		}
	}
}

func TestPruneRunNeverDropsAReporter(t *testing.T) {
	syntax, info := check(t, "package p\n\nfunc F() {}\n")
	n := factRun(t, "printf", "inline")
	if got, want := names(n.pruneRun(syntax, info)), names(n.run); !slices.Equal(got, want) {
		t.Errorf("run changed for reporters: %v, want %v", got, want)
	}
}

func TestPruneRunKeepsAnAnalyzerAKeptOneRequires(t *testing.T) {
	syntax, info := check(t, "package p\n\nfunc F() {}\n")
	n := factRun(t)
	reader := &analysis.Analyzer{Name: "reader", Doc: "d", Requires: []*analysis.Analyzer{printfAnalyzer(t, n)}, Run: func(*analysis.Pass) (any, error) { return nil, nil }}
	n.run = append(n.run, reader)
	n.reports[reader] = true
	if got := names(n.pruneRun(syntax, info)); !slices.Contains(got, "printf") {
		t.Errorf("printf dropped though reader requires it: %v", got)
	}
}

func printfAnalyzer(t *testing.T, n *node) *analysis.Analyzer {
	t.Helper()
	for _, a := range n.run {
		if a.Name == "printf" {
			return a
		}
	}
	t.Fatal("printf is not in the run")
	return nil
}
