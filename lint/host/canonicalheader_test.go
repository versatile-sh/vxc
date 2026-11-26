package host_test

import (
	"slices"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func canonicalheaderLinter(t *testing.T) host.Linter {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "canonicalheader" })
	return host.Linters[i]
}

func TestEveryCanonicalheaderSettingChangesTheFindings(t *testing.T) {
	cases := []struct {
		pkg      string
		settings map[string]any
	}{
		{"canonicalheadernodefault", map[string]any{"use-default-exclusions": false}},
		{"canonicalheaderexclusions", map[string]any{"exclusions": []any{"x-api-key", "  x-sub,x-extra  ", ""}}},
		{"canonicalheaderexclusions", map[string]any{"exclusions": "x-api-key,x-sub,x-extra"}},
		{"canonicalheader", map[string]any{"use-default-exclusions": "t"}},
		{"canonicalheader", map[string]any{"use-default-exclusions": nil}},
	}
	l := canonicalheaderLinter(t)
	for _, c := range cases {
		a, err := l.Configure(c.settings)
		if err != nil {
			t.Fatal(err)
		}
		analysistest.Run(t, analysistest.TestData(), a, c.pkg)
	}
}

func TestCanonicalheaderSettingsAreNotSharedAcrossConcurrentRuns(t *testing.T) {
	l := canonicalheaderLinter(t)
	var wg sync.WaitGroup
	for range 4 {
		for _, c := range []struct {
			pkg      string
			settings map[string]any
		}{
			{"canonicalheadernodefault", map[string]any{"use-default-exclusions": false}},
			{"canonicalheader", map[string]any{"use-default-exclusions": true}},
		} {
			a, err := l.Configure(c.settings)
			if err != nil {
				t.Fatal(err)
			}
			wg.Go(func() { analysistest.Run(t, analysistest.TestData(), a, c.pkg) })
		}
	}
	wg.Wait()
}

func TestCanonicalheaderRefusesWhatGolangciLintRefuses(t *testing.T) {
	l := canonicalheaderLinter(t)
	for _, v := range []any{"yes", "on", []any{true}, map[string]any{}} {
		if _, err := l.Configure(map[string]any{"use-default-exclusions": v}); err == nil {
			t.Errorf("use-default-exclusions: %v accepted", v)
		}
	}
	for _, v := range []any{[]any{[]any{"a"}}, map[string]any{"a": "b"}} {
		if _, err := l.Configure(map[string]any{"exclusions": v}); err == nil {
			t.Errorf("exclusions: %v accepted", v)
		}
	}
}
