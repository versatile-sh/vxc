package native_test

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
	"github.com/versatile-sh/vxc/lint/typed/native"
)

func TestNativeLintersReportTheSameFindingsInTheSameOrderOnEveryRun(t *testing.T) {
	t.Parallel()
	var analyzers []*analysis.Analyzer
	analyzers = append(analyzers, native.Checks...)
	for _, l := range native.Linters {
		analyzers = append(analyzers, l.Analyzer)
	}
	as := make([]typed.Analyzer, 0, len(analyzers))
	for _, a := range analyzers {
		if !selected(t, a.Name) {
			continue
		}
		r, ok := full.Registry[a.Name]
		if !ok {
			t.Fatalf("the native analyzer %s has no registry entry", a.Name)
		}
		as = append(as, typed.Analyzer{Linter: r.Linter, Ext: full.Extension(), Analyzer: a})
	}
	if len(as) == 0 {
		t.Log("-oracle.rules leaves out every native analyzer")
		return
	}
	t.Run("same-position-ties", func(t *testing.T) {
		t.Parallel()
		assertDeterministic(t, tieModule(t), as, 2)
	})
	if os.Getenv("VXC_DETERMINISM_FULL") != "1" {
		return
	}
	for _, f := range fixtures(t) {
		if f.flags != "" || !selected(t, f.check) {
			continue
		}
		t.Run(filepath.Join(f.set, f.check, f.version), func(t *testing.T) {
			t.Parallel()
			assertDeterministic(t, f.module(t), slices.DeleteFunc(slices.Clone(as), func(a typed.Analyzer) bool { return !f.runs(a.Name) }), 3)
		})
	}
}

func assertDeterministic(t *testing.T, dir string, as []typed.Analyzer, runs int) {
	t.Helper()
	var first []string
	for i := range runs {
		res := run(t, dir, loader(t, dir), as)
		got := make([]string, 0, len(res.Findings))
		for _, d := range res.Findings {
			got = append(got, fmt.Sprintf("%s:%d:%d %s %s", d.Pos.Filename, d.Pos.Line, d.Pos.Column, d.Rule, d.Message))
		}
		if i == 0 {
			first = got
			continue
		}
		if !slices.Equal(first, got) {
			t.Errorf("run %d reports other findings or another order than run 1: first difference at %d of %d/%d findings",
				i+1, firstMismatch(first, got), len(first), len(got))
			return
		}
	}
}

func tieModule(t *testing.T) string {
	t.Helper()
	var b strings.Builder
	b.WriteString("package tie\n\n")
	for i := range 20 {
		fmt.Fprintf(&b, "func f%d(s, t, u string) string {\n", i)
		for range 8 {
			b.WriteString("\t_ = len(s + t + u)\n")
		}
		b.WriteString("\treturn s + t + u\n}\n\n")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/tie\n\ngo 1.22\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tie.go"), []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func firstMismatch(a, b []string) int {
	for i := range min(len(a), len(b)) {
		if a[i] != b[i] {
			return i
		}
	}
	return min(len(a), len(b))
}
