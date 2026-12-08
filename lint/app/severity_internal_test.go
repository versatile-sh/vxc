package app

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func TestGolangciSeverityFollowsSeverityProcessor(t *testing.T) {
	line := func() (string, bool) { return "\tvar x = 1", true }
	noLine := func() (string, bool) { return "", false }
	rules := compileSeverityRules([]migrate.SeverityRule{
		{Linters: []string{"gosec"}, Severity: "@linter"},
		{Source: `^\tvar`, Severity: "medium"},
		{Path: `^a/`, Severity: "low"},
		{Text: "(", Severity: "never"},
		{Severity: "empty-rule"},
	})
	for _, tc := range []struct {
		name, def, own, linter, rel string
		line                        func() (string, bool)
		rules                       []severityRule
		want                        string
	}{
		{"nothing configured keeps the linter's", "", "high", "gosec", "b/x.go", line, nil, "high"},
		{"default applies when no rule matches", "warning", "high", "godox", "b/x.go", noLine, rules, "warning"},
		{"a rule with @linter keeps the linter's", "warning", "high", "gosec", "a/x.go", line, rules, "high"},
		{"the first matching rule wins", "warning", "", "godox", "a/x.go", line, rules, "medium"},
		{"an unreadable line does not match source", "warning", "", "godox", "a/x.go", noLine, rules, "low"},
		{"default @linter keeps the linter's", "@linter", "high", "godox", "b/x.go", noLine, rules, "high"},
		{"default @linter with no linter severity is empty", "@linter", "", "godox", "b/x.go", noLine, rules, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := golangciSeverity(tc.rules, tc.def, tc.own, tc.linter, tc.rel, "msg", tc.line); got != tc.want {
				t.Fatalf("severity %q, want %q", got, tc.want)
			}
		})
	}
}
