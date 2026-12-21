package typed_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	. "github.com/versatile-sh/vxc/lint/typed"
)

func TestADependencyKeepsTheFactModernizeReadsAcrossPackages(t *testing.T) {
	for _, pattern := range []string{".", "./..."} {
		dir := t.TempDir()
		for name, src := range map[string]string{
			"go.mod":     "module example.com/m\n\ngo 1.26\n",
			"m.go":       "package m\n\nimport \"example.com/m/dep\"\n\nvar V = dep.Ptr(1)\n",
			"dep/dep.go": "package dep\n\n//go:fix inline\nfunc Ptr(x int) *int { return new(x) }\n\nfunc Of(x int) *int { return &x }\n",
			"n.go":       "package m\n\nimport \"example.com/m/dep\"\n\nvar W = dep.Of(2)\n",
		} {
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
		calls := 0
		for _, f := range res.Findings {
			if filepath.Base(f.Pos.Filename) == "n.go" && strings.Contains(f.Message, "newexpr") {
				calls++
			}
		}
		if calls != 1 {
			t.Errorf("%s: %d findings on the call of a function that only takes an address, want 1: %+v", pattern, calls, res.Findings)
		}
	}
}
