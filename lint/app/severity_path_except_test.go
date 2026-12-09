package app_test

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

// TestSeverityPathExceptMatchesGolangciLint checks a severity rule with path-except against golangci-lint 2.15.0:
// a/a.go stays error; b/b.go and sub/c/c.go, which the expression does not match, are warning.
func TestSeverityPathExceptMatchesGolangciLint(t *testing.T) {
	const cfg = "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nseverity:\n  default: error\n  rules:\n    - linters: [gochecknoinits]\n      path-except: \"^a/\"\n      severity: warning\n"
	const initOnly = "package %s\n\nfunc init() {}\n"
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		".golangci.yml": cfg,
		"a/a.go":        fmt.Sprintf(initOnly, "a"),
		"b/b.go":        fmt.Sprintf(initOnly, "b"),
		"sub/c/c.go":    "package c\n\nfunc init() {}\n",
	})
	out, errOut, err := lintIn(dir, "-no-cache", "-delegate=false", "-typed-engine", "off", "-format", "json")
	if vxlinttest.Failed(err) {
		t.Fatalf("%v: %s", err, errOut)
	}
	var got []struct {
		File     string `json:"file"`
		Rule     string `json:"rule"`
		Severity string `json:"severity"`
	}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json output: %v\n%s", err, out)
	}
	perFile := map[string][]string{}
	for _, f := range got {
		name := filepath.ToSlash(f.File)
		switch {
		case strings.Contains(name, "a/a.go"):
			perFile["a/a.go"] = append(perFile["a/a.go"], f.Severity)
		case strings.Contains(name, "b/b.go"):
			perFile["b/b.go"] = append(perFile["b/b.go"], f.Severity)
		case strings.Contains(name, "sub/c/c.go"):
			perFile["sub/c/c.go"] = append(perFile["sub/c/c.go"], f.Severity)
		}
	}
	want := map[string]string{"a/a.go": "error", "b/b.go": "warning", "sub/c/c.go": "warning"}
	for name, sev := range want {
		if got := perFile[name]; len(got) != 1 || got[0] != sev {
			t.Errorf("%s severities = %v, want [%s] (golangci-lint 2.15.0)", name, got, sev)
		}
	}
}
