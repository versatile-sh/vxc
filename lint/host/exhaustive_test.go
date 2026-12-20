package host_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/host"
	"github.com/versatile-sh/vxc/lint/host/internal/shared"
)

const exhaustivePkg = "exhaustivefx"

func exhaustiveCases(t *testing.T) (cases map[string]map[string]any, golden map[string][]string) {
	t.Helper()
	for file, into := range map[string]any{"cases.json": &cases, "golden.json": &golden} {
		raw, err := os.ReadFile(filepath.Join("testdata", "exhaustive", file))
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, into); err != nil {
			t.Fatal(err)
		}
	}
	return cases, golden
}

func exhaustiveAnalyzer(t *testing.T, settings map[string]any) *analysis.Analyzer {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "exhaustive" })
	a, err := host.Linters[i].Configure(settings)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func exhaustiveFindings(t *testing.T, a *analysis.Analyzer) []string {
	t.Helper()
	out := diagnosticsOf(t, a, exhaustivePkg)
	slices.Sort(out)
	return slices.Compact(out)
}

func TestExhaustiveFindsWhatGolangciLintFindsForEverySetting(t *testing.T) {
	cases, golden := exhaustiveCases(t)
	if len(cases) != len(golden) {
		t.Fatalf("%d cases, %d golden entries", len(cases), len(golden))
	}
	for name, settings := range cases {
		t.Run(name, func(t *testing.T) {
			got := exhaustiveFindings(t, exhaustiveAnalyzer(t, settings))
			if want := golden[name]; !slices.Equal(got, want) {
				t.Fatalf("findings differ from golangci-lint 2.15.0\n got: %q\nwant: %q", got, want)
			}
		})
	}
}

func TestEveryExhaustiveSettingChangesTheFindings(t *testing.T) {
	_, golden := exhaustiveCases(t)
	for name, settings := range map[string]string{
		"check":                        "check-all",
		"default-signifies-exhaustive": "default-signifies-exhaustive",
		"default-case-required":        "default-case-required",
		"package-scope-only":           "package-scope-only",
		"explicit-exhaustive":          "explicit-exhaustive",
		"ignore-constants":             "ignore-constants",
		"ignore-types":                 "ignore-types",
		"only-types":                   "only-types",
		"explicit-exhaustive-switch":   "explicit-exhaustive-switch-old",
		"explicit-exhaustive-map":      "explicit-exhaustive-map-old",
		"ignore-enum-members":          "ignore-enum-members-old",
		"ignore-enum-types":            "ignore-enum-types-old",
		"case-nil-required":            "case-nil-required",
		"only-iota-constants":          "only-iota-constants",
		"disregard-constants-bitwise":  "disregard-constants-bitwise",
	} {
		if slices.Equal(golden[settings], golden["default"]) {
			t.Errorf("%s: the %s case reports what the default reports, so the fixture cannot show the setting reaching the analyzer", name, settings)
		}
	}
}

func TestExhaustiveSettingsDoNotLeakBetweenConfigurations(t *testing.T) {
	cases, golden := exhaustiveCases(t)
	order := []string{"ignore-types", "only-types", "default", "package-scope-only", "default", "ignore-types", "default"}
	for _, name := range order {
		if got := exhaustiveFindings(t, exhaustiveAnalyzer(t, cases[name])); !slices.Equal(got, golden[name]) {
			t.Fatalf("after configurations %v: %s reports %q, want %q", order, name, got, golden[name])
		}
	}
}

func TestExhaustiveSettingsAreRaceFreeAcrossConcurrentRuns(t *testing.T) {
	cases, golden := exhaustiveCases(t)
	names := []string{"default", "ignore-types", "package-scope-only", "only-types", "default-signifies-exhaustive", "ignore-constants"}
	var wg sync.WaitGroup
	for n := range 2 * len(names) {
		name := names[n%len(names)]
		a := exhaustiveAnalyzer(t, cases[name])
		wg.Go(func() {
			if got := exhaustiveFindings(t, a); !slices.Equal(got, golden[name]) {
				t.Errorf("%s: concurrent run reports %q, want %q", name, got, golden[name])
			}
		})
	}
	wg.Wait()
}

func TestExhaustiveRejectsWhatGolangciLintRejects(t *testing.T) {
	for name, settings := range map[string]map[string]any{
		"unknown check element":       {"check": []any{"bogus"}},
		"empty check element":         {"check": []any{""}},
		"bad ignore-constants regexp": {"ignore-constants": []any{"("}},
		"bad ignore-types regexp":     {"ignore-types": []any{"["}},
		"bad only-types regexp":       {"only-types": []any{"*"}},
		"bad old ignore-enum-members": {"ignore-enum-members": "("},
		"bad old ignore-enum-types":   {"ignore-enum-types": "["},
		"unknown key":                 {"check-generated": true},
	} {
		if err := configureHosted("exhaustive", settings); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestExhaustiveWarnsOfTheKeysGolangciLintHasReplaced(t *testing.T) {
	var buf bytes.Buffer
	prev := shared.Warnings
	shared.Warnings = &buf
	t.Cleanup(func() { shared.Warnings = prev })
	if err := configureHosted("exhaustive", map[string]any{
		"explicit-exhaustive-switch": true, "explicit-exhaustive-map": true, "ignore-enum-members": "A", "ignore-enum-types": "B", "check": []any{"map"},
	}); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"'explicit-exhaustive-switch' has been replaced by 'explicit-exhaustive'", "'explicit-exhaustive-map' has been replaced by 'explicit-exhaustive'",
		"'ignore-enum-members' has been replaced by 'ignore-constants'", "'ignore-enum-types' has been replaced by 'ignore-types'",
		"'map' has been replaced by 'mapliteral'",
	} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("no warning containing %q in %q", want, buf.String())
		}
	}
}
