package host_test

import (
	"slices"
	"strings"
	"testing"

	"golang.org/x/tools/go/analysis/analysistest"

	"github.com/versatile-sh/vxc/lint/host"
)

func reviveConfigure(t *testing.T, settings map[string]any) error {
	t.Helper()
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "revive" })
	_, err := host.Linters[i].Configure(settings)
	return err
}

func TestReviveSettingsReachTheRules(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "revive" })
	a, err := host.Linters[i].Configure(map[string]any{
		"max-open-files":       2,
		"severity":             "error",
		"enable-default-rules": true,
		"confidence":           0.1,
		"directives":           []any{map[string]any{"name": "specify-disable-reason", "severity": "error"}},
		"rules": []any{
			map[string]any{"name": "argument-limit", "severity": "warning", "arguments": []any{2}},
			map[string]any{"name": "var-naming", "disabled": true},
			map[string]any{"name": "error-strings", "exclude": []any{"**/excluded.go"}},
			map[string]any{"name": "package-comments", "disabled": true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "revivesettings")
}

func TestReviveEnableAllRules(t *testing.T) {
	i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "revive" })
	a, err := host.Linters[i].Configure(map[string]any{"enable-all-rules": true})
	if err != nil {
		t.Fatal(err)
	}
	analysistest.Run(t, analysistest.TestData(), a, "reviveall")
}

func TestReviveRejectsBadSettings(t *testing.T) {
	cases := []struct {
		settings map[string]any
		want     string
	}{
		{map[string]any{"rules": []any{map[string]any{"name": "no-such-rule"}}}, "cannot find rule: no-such-rule"},
		{map[string]any{"rules": []any{map[string]any{"name": "argument-limit", "arguments": []any{"x"}}}}, "cannot configure rule"},
		{map[string]any{"enable-all-rules": true, "enable-default-rules": true}, "cannot be combined"},
	}
	for _, c := range cases {
		if err := reviveConfigure(t, c.settings); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v: error %v, want %q", c.settings, err, c.want)
		}
	}
}

func TestReviveSettingsWithoutRulesRunNoRules(t *testing.T) {
	for _, s := range []map[string]any{{"severity": "error"}, {"error-code": 1}, {"warning-code": 1}, {"confidence": 0.0}} {
		i := slices.IndexFunc(host.Linters, func(l host.Linter) bool { return l.Name == "revive" })
		a, err := host.Linters[i].Configure(s)
		if err != nil {
			t.Fatalf("%v: %v", s, err)
		}
		analysistest.Run(t, analysistest.TestData(), a, "revivenorules")
	}
}
