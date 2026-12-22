package typed

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

func modernizeRun(t *testing.T, pattern string, files map[string]string) Result {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.26\n"
	for name, src := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	as, err := Select([]string{"modernize"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := Run(t.Context(), Options{Dir: dir, Patterns: []string{pattern}, Analyzers: as, Loader: GoList{}, Store: cache.NewMemory(), Workers: 2, Version: "v1", Levers: AllLevers()})
	if err != nil || len(res.Errors) > 0 {
		t.Fatalf("%s: %v %v", pattern, err, res.Errors)
	}
	return res
}

func TestADependencyKeepsTheFactModernizeReadsAcrossPackages(t *testing.T) {
	for _, pattern := range []string{".", "./..."} {
		res := modernizeRun(t, pattern, map[string]string{
			"m.go":       "package m\n\nimport \"example.com/m/dep\"\n\nvar W = dep.Of(2)\n",
			"dep/dep.go": "package dep\n\nfunc Of(x int) *int { return &x }\n",
		})
		calls := 0
		for _, f := range res.Findings {
			if filepath.Base(f.Pos.Filename) == "m.go" && strings.Contains(f.Message, "newexpr") {
				calls++
			}
		}
		if calls != 1 {
			t.Errorf("%s: %d findings on the call of a function that only takes an address, want 1: %+v", pattern, calls, res.Findings)
		}
	}
}

func TestABareReturnInASortFunctionDoesNotStopModernize(t *testing.T) {
	modernizeRun(t, ".", map[string]string{
		"m.go": "package m\n\nimport \"sort\"\n\nfunc F(xs []int) { sort.Slice(xs, func(i, j int) (less bool) { return }) }\n",
	})
}

func TestAnotherAnalyzerCalledModernizeKeepsItsFacts(t *testing.T) {
	a := *auditMark
	a.Name = "modernize"
	res, err := Run(t.Context(), Options{Dir: auditFixture(t), Patterns: []string{"./b"}, Analyzers: []Analyzer{{Analyzer: &a}}, Loader: GoList{}, Workers: 2, Version: "v1", Levers: AllLevers()})
	if err != nil || len(res.Errors) > 0 || len(res.Findings) != 1 {
		t.Errorf("the fact of its dependency was lost: %v %v %+v", err, res.Errors, res.Findings)
	}
}
