package host_test

import (
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func gocritic(t *testing.T, settings map[string]any) (*analysis.Analyzer, error) {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "gocritic" })
	return host.Linters[i].Configure(settings)
}

func TestGocriticSettings(t *testing.T) {
	cases := []struct {
		pkg      string
		settings map[string]any
	}{
		{"gocriticparam", map[string]any{"enabled-checks": []any{"hugeParam"}, "settings": map[string]any{"hugeparam": map[string]any{"sizethreshold": 8}}}},
		{"gocriticdisabled", map[string]any{"disabled-checks": []any{"appendAssign"}}},
		{"gocriticdisableall", map[string]any{"disable-all": true, "enabled-checks": []any{"hugeParam"}}},
		{"gocriticenableall", map[string]any{"enable-all": true, "disabled-checks": []any{"elseif"}}},
		{"gocritictags", map[string]any{"enabled-tags": []any{"performance"}, "disabled-tags": []any{"diagnostic"}}},
		{"gocriticruleguard", map[string]any{"disable-all": true, "enabled-checks": []any{"ruleguard"}, "settings": map[string]any{"ruleguard": map[string]any{"rules": "testdata/src/gocriticruleguard/rules/rules.go", "failOn": "all"}}}},
		{"gocriticembedded", map[string]any{}},
		{"gocriticembeddedoff", map[string]any{"disabled-checks": []any{"switchTrue"}}},
		{"gocritic", map[string]any{"settings": map[string]any{"hugeParam": map[string]any{"sizeThreshold": 8}}}},
	}
	for _, c := range cases {
		t.Run(c.pkg, func(t *testing.T) {
			a, err := gocritic(t, c.settings)
			if err != nil {
				t.Fatal(err)
			}
			analysistest.Run(t, analysistest.TestData(), a, c.pkg)
		})
	}
}

func TestGocriticRejectsWhatGolangciLintRejects(t *testing.T) {
	cases := []struct {
		settings map[string]any
		want     string
	}{
		{map[string]any{"enable-all": true, "disable-all": true}, "choose either enable-all or disable-all"},
		{map[string]any{"enable-all": true, "enabled-checks": []any{"hugeParam"}}, "enabled-checks is redundant with enable-all"},
		{map[string]any{"enable-all": true, "enabled-tags": []any{"style"}}, "enabled-tags is redundant with enable-all"},
		{map[string]any{"disable-all": true, "disabled-checks": []any{"elseif"}}, "disabled-checks is redundant with disable-all"},
		{map[string]any{"disable-all": true, "disabled-tags": []any{"style"}}, "disabled-tags is redundant with disable-all"},
		{map[string]any{"disable-all": true}, "disable-all requires enabled-tags or enabled-checks"},
		{map[string]any{"enabled-checks": []any{"HUGEPARAM"}}, `unknown checker "HUGEPARAM" in enabled-checks`},
		{map[string]any{"disabled-checks": []any{"noSuch"}}, `unknown checker "noSuch" in disabled-checks`},
		{map[string]any{"enabled-tags": []any{"security"}}, `unknown checker tag "security" in enabled-tags`},
		{map[string]any{"disabled-tags": []any{"nosuch"}}, `unknown checker tag "nosuch" in disabled-tags`},
		{map[string]any{"enabled-checks": []any{"hugeParam"}, "disabled-checks": []any{"hugeParam"}}, `checker "hugeParam" appears in both enabled-checks and disabled-checks`},
		{map[string]any{"enabled-tags": []any{"performance"}, "disabled-tags": []any{"performance"}}, `checker tag "performance" appears in both enabled-tags and disabled-tags`},
		{map[string]any{"enable-all": true, "disabled-tags": []any{"diagnostic", "style", "performance", "experimental", "opinionated"}}, "no checkers selected"},
		{map[string]any{"settings": map[string]any{"noSuch": map[string]any{"x": 1}}}, `unknown checker "noSuch" in settings`},
		{map[string]any{"enabled-checks": []any{"hugeParam"}, "settings": map[string]any{"hugeParam": map[string]any{"nope": 1}}}, `unknown parameter "nope" for checker "hugeParam" (available: sizeThreshold)`},
		{map[string]any{"enabled-checks": []any{"hugeParam"}, "settings": map[string]any{"hugeParam": map[string]any{"sizeThreshold": "abc"}}}, "want an integer"},
		{map[string]any{"enabled-checks": []any{"ruleguard"}, "settings": map[string]any{"ruleguard": map[string]any{"rules": "${base-path}/rules.go"}}}, "placeholders are resolved only in a .golangci.yml read directly"},
	}
	for _, c := range cases {
		_, err := gocritic(t, c.settings)
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: got %v, want %q", c.settings, err, c.want)
		}
	}
}

func TestGocriticParamsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	small, err := gocritic(t, map[string]any{"enabled-checks": []any{"hugeParam"}, "settings": map[string]any{"hugeParam": map[string]any{"sizeThreshold": 8}}})
	if err != nil {
		t.Fatal(err)
	}
	def := host.Linters[slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "gocritic" })].Analyzer
	var wg sync.WaitGroup
	for n := range 8 {
		if n%2 == 0 {
			wg.Go(func() { analysistest.Run(t, analysistest.TestData(), small, "gocriticparam") })
		} else {
			wg.Go(func() { analysistest.Run(t, analysistest.TestData(), def, "gocritic") })
		}
	}
	wg.Wait()
}
