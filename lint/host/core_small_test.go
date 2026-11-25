package host_test

import (
	"slices"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func TestSmallCoreSettings(t *testing.T) {
	cases := []struct {
		linter, pkg string
		settings    map[string]any
	}{
		{"nakedret", "nakedret", map[string]any{}},
		{"nakedret", "nakedretzero", map[string]any{"max-func-lines": 0}},
		{"copyloopvar", "copyloopvaralias", map[string]any{"check-alias": true}},
		{"whitespace", "whitespacemulti", map[string]any{"multi-if": true, "multi-func": true}},
	}
	for _, c := range cases {
		t.Run(c.pkg, func(t *testing.T) {
			i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == c.linter })
			a, err := host.Linters[i].Configure(c.settings)
			if err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, analysistest.TestData(), a, c.pkg)
		})
	}
}

func TestCopyloopvarSettingsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	t.Parallel()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "copyloopvar" })
	for n := range 8 {
		a, err := host.Linters[i].Configure(map[string]any{"check-alias": n%2 == 0})
		if err != nil {
			t.Fatal(err)
		}
		pkg := "copyloopvar"
		if n%2 == 0 {
			pkg = "copyloopvaralias"
		}
		t.Run(pkg, func(t *testing.T) {
			t.Parallel()
			analysistest.Run(t, analysistest.TestData(), a, pkg)
		})
	}
}
