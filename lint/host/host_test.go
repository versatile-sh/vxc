package host_test

import (
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/typedapi"
)

func TestLinters(t *testing.T) {
	for _, l := range host.Linters {
		t.Run(l.Name, func(t *testing.T) {
			files, _ := filepath.Glob(filepath.Join(analysistest.TestData(), "src", l.Name, "*.go"))
			if testing.Short() || len(files) == 0 {
				t.Skip("covered by the linter's own test or the conformance scenarios against golangci-lint")
			}
			analysistest.Run(t, analysistest.TestData(), l.Analyzer, l.Name)
		})
	}
}

func TestSettings(t *testing.T) {
	cases := []struct {
		linter, pkg string
		settings    map[string]any
	}{
		{"errcheck", "errcheckblank", map[string]any{"check-blank": true, "check-type-assertions": true}},
		{"bodyclose", "bodycloseconsume", map[string]any{"check-consumption": true}},
		{"ineffassign", "ineffassignescaping", map[string]any{"check-escaping-errors": true}},
		{"ineffassign", "ineffassignescapingoff", map[string]any{"check-escaping-errors": false}},
		{"unused", "unusedfields", map[string]any{"field-writes-are-uses": false}},
		{"unused", "unusedsameline", map[string]any{"local-variables-are-used": false, "parameters-are-used": false}},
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

func TestBodycloseSettingsDoNotLeakAcrossConfigurations(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "bodyclose" })
	consuming, err := host.Linters[i].Configure(map[string]any{"check-consumption": true})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), host.Linters[i].Analyzer, "bodycloseclosed")
	if _, err := host.Linters[i].Configure(nil); err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), consuming, "bodycloseconsume")
}

func TestUnknownSetting(t *testing.T) {
	for _, l := range host.Linters {
		if l.Configure == nil {
			continue
		}
		if _, err := l.Configure(map[string]any{"no-such-key": true}); err == nil {
			t.Errorf("%s accepted an unknown setting", l.Name)
		}
	}
}

func TestGovetDefaultsArePasses(t *testing.T) {
	for _, n := range typedapi.GovetDefaults {
		if !slices.ContainsFunc(host.GovetPasses, func(a *analysis.Analyzer) bool { return a.Name == n }) {
			t.Errorf("default %s is not a pass", n)
		}
	}
}

func TestUnconvertSettingsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "unconvert" })
	var wg sync.WaitGroup
	for n := range 8 {
		a, err := host.Linters[i].Configure(map[string]any{"fast-math": n%2 == 0, "safe": n%4 < 2})
		if err != nil {
			t.Fatal(err)
		}
		wg.Go(func() { analysistest.Run(t, analysistest.TestData(), a, "unconvert") })
	}
	wg.Wait()
}

func TestUnconvertReportsFilesWithLineDirectives(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "unconvert" })
	analysistest.Run(t, analysistest.TestData(), host.Linters[i].Analyzer, "unconvertline")
}

func TestMisspellLocale(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "misspell" })
	for _, c := range []struct {
		locale string
		ok     bool
	}{{"US", true}, {"uk", true}, {"GB", true}, {"ZZ", true}, {"", true}, {"NZ", false}, {"au", false}, {"CA", false}} {
		_, err := host.Linters[i].Configure(map[string]any{"locale": c.locale})
		if (err == nil) != c.ok {
			t.Errorf("locale %q: err = %v, want ok = %v", c.locale, err, c.ok)
		}
	}
}
