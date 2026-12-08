package migrate_test

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/versatile-sh/vxc/lint/migrate"
)

func TestOutputKeepsEverySeverityRuleInOrder(t *testing.T) {
	const rules = `
  rules:
    - linters: [errcheck]
      severity: info
    - path: _test\.go
      text: Error
      severity: low
    - path-except: internal/
      source: ^var
      linters: [godox]
      severity: high
`
	for _, tc := range []struct {
		name, config, def string
		text, source      string
	}{
		{"v2 is case sensitive", "version: \"2\"\nseverity:\n  default: warning\n" + rules, "warning", "Error", "^var"},
		{"v1 folds text and source by default", "severity:\n  default-severity: warning\n" + rules, "warning", "(?i)Error", "(?i)^var"},
		{"v1 case-sensitive keeps them", "severity:\n  default-severity: warning\n  case-sensitive: true\n" + rules, "warning", "Error", "^var"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, ".golangci.yml"), []byte(tc.config), 0o600); err != nil {
				t.Fatal(err)
			}
			res, ok, err := migrate.Golangci(dir, dir)
			if err != nil || !ok {
				t.Fatalf("read: ok=%v err=%v", ok, err)
			}
			want := []migrate.SeverityRule{
				{Linters: []string{"errcheck"}, Severity: "info"},
				{Path: `_test\.go`, Text: tc.text, Severity: "low"},
				{Linters: []string{"godox"}, PathExcept: "internal/", Source: tc.source, Severity: "high"},
			}
			if res.Output.SeverityDefault != tc.def || !reflect.DeepEqual(res.Output.SeverityRules, want) {
				t.Fatalf("default %q rules %+v, want %q %+v", res.Output.SeverityDefault, res.Output.SeverityRules, tc.def, want)
			}
		})
	}
}
