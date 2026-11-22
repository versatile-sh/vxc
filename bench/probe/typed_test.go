package probe_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/printf"

	"github.com/kisielk/errcheck/errcheck"

	"github.com/versatile-sh/vxc/bench/probe"
)

func fixture(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.22\n"
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

var wrapper = map[string]string{
	"lib/lib.go":      "package lib\n\nimport \"fmt\"\n\nfunc Logf(format string, args ...any) string { return fmt.Sprintf(format, args...) }\n",
	"app/app.go":      "package app\n\nimport (\n\t\"os\"\n\n\t\"example.com/m/lib\"\n)\n\nfunc Run() {\n\tos.Remove(\"x\")\n\t_ = lib.Logf(\"%d\", \"x\")\n}\n",
	"app/app_test.go": "package app\n\nimport \"testing\"\n\nfunc TestRun(t *testing.T) { Run() }\n",
}

func TestGoListCountsRootsAndDependencies(t *testing.T) {
	l, err := probe.GoList(t.Context(), time.Now, fixture(t, wrapper), "./app", probe.ListOptions{LoaderOnly: true})
	if err != nil {
		t.Fatal(err)
	}
	if l.Roots != 1 || len(l.Packages) < 4 {
		t.Fatalf("roots=%d packages=%d, want 1 root and its dependencies", l.Roots, len(l.Packages))
	}
}

func TestTypeCheckReportsRootErrorsAndKeepsTestVariantsOnce(t *testing.T) {
	files := map[string]string{"a/a.go": "package a\n\nfunc F() int { return \"s\" }\n", "a/a_test.go": "package a\n\nimport \"testing\"\n\nfunc TestF(t *testing.T) { F() }\n"}
	for _, bodies := range []bool{false, true} {
		got, err := probe.TypeCheck(t.Context(), time.Now, fixture(t, files), "./...", probe.TypedOptions{Test: true, DepBodies: bodies})
		if err != nil {
			t.Fatal(err)
		}
		if got.Roots != 1 || got.RootErrors != 1 {
			t.Fatalf("bodies=%v roots=%d root errors=%d", bodies, got.Roots, got.RootErrors)
		}
	}
}

func TestAnalyzeFindsErrcheckAndNeedsDependencyBodiesForPrintfFacts(t *testing.T) {
	as := []*analysis.Analyzer{errcheck.Analyzer, printf.Analyzer}
	dir := fixture(t, wrapper)
	cases := []struct {
		name     string
		opts     probe.TypedOptions
		findings int
	}{
		{"dependencies without bodies lose the wrapper fact", probe.TypedOptions{}, 1},
		{"dependencies with bodies keep it", probe.TypedOptions{DepBodies: true}, 2},
	}
	for _, c := range cases {
		got, err := probe.Analyze(t.Context(), time.Now, dir, "./app", c.opts, as)
		if err != nil {
			t.Fatal(c.name, err)
		}
		if len(got.Findings) != c.findings {
			t.Fatalf("%s: findings = %v, want %d", c.name, got.Findings, c.findings)
		}
	}
}
