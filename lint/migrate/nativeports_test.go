package migrate

import (
	"slices"
	"testing"
)

func TestTagliatelleAndWslV5AreNotDelegated(t *testing.T) {
	cases := []struct{ name, linter, golangci string }{
		{"tagliatelle bare", "tagliatelle", "version: \"2\"\nlinters:\n  default: none\n  enable: [tagliatelle]\n"},
		{"tagliatelle settings", "tagliatelle", "version: \"2\"\nlinters:\n  default: none\n  enable: [tagliatelle]\n  settings:\n    tagliatelle:\n      case:\n        use-field-name: true\n        ignored-fields: [ID]\n        rules:\n          json: snake\n          yaml: kebab\n        extended-rules:\n          json:\n            case: camel\n            extra-initialisms: true\n        overrides:\n          - pkg: foo/bar\n            ignore: true\n"},
		{"wsl_v5 bare", "wsl_v5", "version: \"2\"\nlinters:\n  default: none\n  enable: [wsl_v5]\n"},
		{"wsl_v5 settings", "wsl_v5", "version: \"2\"\nlinters:\n  default: none\n  enable: [wsl_v5]\n  settings:\n    wsl_v5:\n      allow-first-in-block: false\n      allow-whole-block: true\n      branch-max-lines: 4\n      case-max-lines: 3\n      cuddle-max-statements: 2\n      default: all\n      enable: [go]\n      disable: [if]\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _ := migrated(t, c.golangci)
			if slices.Contains(res.Delegate, c.linter) {
				t.Errorf("%s is delegated to golangci-lint (%v), want it run by vxlint", c.linter, res.Delegate)
			}
			if it, ok := item(res, c.linter); !ok || it.Status != Migrated {
				t.Errorf("%s: item %+v, want Migrated", c.linter, it)
			}
		})
	}
}

func TestWslV5AndTagliatelleStayDelegatedWhereGolangciLintWordsOrFixes(t *testing.T) {
	const head = "version: \"2\"\nlinters:\n  default: none\n  enable: "
	cases := []struct {
		name, linter, golangci string
		delegated              bool
	}{
		{"wsl_v5 with issues.fix on", "wsl_v5", head + "[wsl_v5]\nissues:\n  fix: true\n", true},
		{"wsl_v5 with issues.fix off", "wsl_v5", head + "[wsl_v5]\nissues:\n  fix: false\n", false},
		{"tagliatelle with issues.fix on", "tagliatelle", head + "[tagliatelle]\nissues:\n  fix: true\n", false},
		{"wsl_v5 wrong-typed limit", "wsl_v5", head + "[wsl_v5]\n  settings:\n    wsl_v5:\n      branch-max-lines: \"x\"\n", true},
		{"tagliatelle wrong-typed rules", "tagliatelle", head + "[tagliatelle]\n  settings:\n    tagliatelle:\n      case:\n        rules: [json]\n", true},
		{"tagliatelle unknown key", "tagliatelle", head + "[tagliatelle]\n  settings:\n    tagliatelle:\n      case:\n        rulez:\n          json: snake\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, _ := migrated(t, c.golangci)
			if got := slices.Contains(res.Delegate, c.linter); got != c.delegated {
				t.Errorf("%s delegated = %v (%v), want %v", c.linter, got, res.Delegate, c.delegated)
			}
		})
	}
}

func TestWslV5WithAnUnknownCheckStaysDelegated(t *testing.T) {
	res, _ := migrated(t, "version: \"2\"\nlinters:\n  default: none\n  enable: [wsl_v5]\n  settings:\n    wsl_v5:\n      enable: [nosuchcheck]\n")
	if !slices.Contains(res.Delegate, "wsl_v5") {
		t.Errorf("delegate %v, want wsl_v5: golangci-lint reports the unknown check and vxlint would word it differently", res.Delegate)
	}
}
