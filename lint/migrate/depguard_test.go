package migrate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func migrateDepguard(t *testing.T, settings string) (string, error) {
	t.Helper()
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [depguard]\n  settings:\n    depguard:\n" + settings
	if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module m\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, ok, err := Golangci(dir, dir)
	if err != nil || !ok {
		return "", err
	}
	return res.Config, nil
}

func TestDepguardIsReadAsGolangciReadsIt(t *testing.T) {
	cfg, err := migrateDepguard(t, `      rules:
        Alpha:
          list-mode: STRICT
          files: "**/*.go"
          allow: [$gostd, 7]
          deny:
            - pkg: 12
              desc: "  padded  "
        empty: {}
        nothing:
        beta:
          unknown: ignored
          deny: [{pkg: x}]
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"alpha:", "list-mode: STRICT", "- '**/*.go'", "- \"7\"", "pkg: \"12\"", "beta:", "import-policy: error"} {
		if !strings.Contains(cfg, want) {
			t.Errorf("config lacks %q:\n%s", want, cfg)
		}
	}
	if strings.Contains(cfg, "empty:") || strings.Contains(cfg, "nothing:") {
		t.Errorf("an empty rule is kept:\n%s", cfg)
	}
}

func TestDepguardWithNoRuleHoldsTheImplicitPolicy(t *testing.T) {
	cfg, err := migrateDepguard(t, "      rules: {}\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(cfg, "import-policy:\n    policies: {}") {
		t.Fatalf("the implicit policy Main is not written:\n%s", cfg)
	}
}

func TestDepguardErrors(t *testing.T) {
	for name, tc := range map[string]struct{ settings, want string }{
		"unclosed brace":     {"      rules:\n        r: {files: ['**/{p.go'], allow: [fmt]}\n", "r: **/{p.go could not be compiled: glob: syntax error at 8: unclosed `{`"},
		"trailing backslash": {"      rules:\n        r: {files: ['**/p.go\\'], allow: [fmt]}\n", "r: **/p.go\\ could not be compiled: glob: syntax error at 8: trailing backslash"},
		"list mode":          {"      rules:\n        r: {list-mode: bogus, deny: [{pkg: x}]}\n", "bogus is not a known list mode"},
		"no list":            {"      rules:\n        r: {files: [$all]}\n", "must have an Allow and/or Deny package list"},
		"deny strings":       {"      rules:\n        r: {deny: [x]}\n", "'linters.settings.depguard.rules[r].deny[0]' expected a map, got 'string'"},
		"allow objects":      {"      rules:\n        r: {allow: [{a: b}]}\n", "allow"},
		"rules a list":       {"      rules: [a]\n", "'linters.settings.depguard.rules[0]' expected a map, got 'string'"},
		"rule a string":      {"      rules:\n        r: text\n", "'linters.settings.depguard.rules[r]' expected a map, got 'string'"},
		"empty entry":        {"      rules:\n        r: {allow: [\"\"]}\n", "allow contains an empty package"},
		"deny no pkg":        {"      rules:\n        r: {deny: [{desc: d}]}\n", "deny contains an empty package"},
	} {
		_, err := migrateDepguard(t, tc.settings)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: %v", name, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: error %v, want %q", name, err, tc.want)
		}
	}
}
