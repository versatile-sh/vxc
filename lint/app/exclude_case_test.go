package app_test

import (
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

// TestV1ExcludeRuleCaseMatchesGolangciLint runs a v1 .golangci.yml on a module whose init function golangci-lint 1.64.8
// reports, and compares whether the finding survives with the exit code that version gave for the same config.
func TestV1ExcludeRuleCaseMatchesGolangciLint(t *testing.T) {
	const module = "module example.com/m\n\ngo 1.24\n"
	const src = "package m\n\nfunc init() {}\n"
	const head = "linters:\n  disable-all: true\n  enable: [gochecknoinits]\nissues:\n"
	tests := []struct {
		name, issues string
		found        bool
	}{
		{"text folds case by default", "  exclude-rules:\n    - linters: [gochecknoinits]\n      text: \"DON'T USE\"\n", false},
		{"text is case-sensitive with exclude-case-sensitive true", "  exclude-rules:\n    - linters: [gochecknoinits]\n      text: \"DON'T USE\"\n  exclude-case-sensitive: true\n", true},
		{"text folds case with exclude-case-sensitive false", "  exclude-rules:\n    - linters: [gochecknoinits]\n      text: \"DON'T USE\"\n  exclude-case-sensitive: false\n", false},
		{"source folds case by default", "  exclude-rules:\n    - linters: [gochecknoinits]\n      source: \"^FUNC INIT\"\n", false},
		{"source is case-sensitive with exclude-case-sensitive true", "  exclude-rules:\n    - linters: [gochecknoinits]\n      source: \"^FUNC INIT\"\n  exclude-case-sensitive: true\n", true},
		{"path is case-sensitive by default", "  exclude-rules:\n    - linters: [gochecknoinits]\n      path: \"^A/\"\n", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			vxlinttest.Write(t, dir, map[string]string{"go.mod": module, "a.go": src, ".golangci.yml": head + tc.issues})
			_, errOut, err := lintIn(dir, "-no-cache", "-delegate=false")
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			if found(err) != tc.found {
				t.Errorf("finding kept = %v, want %v (golangci-lint 1.64.8)", found(err), tc.found)
			}
		})
	}
}
