package app_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

// TestV1LintersExclusionsMatchGolangciLint compares the files vxlint reports with the ones golangci-lint 1.64.8 reported
// for the same linters.exclusions section of a v1 file, which that version reads.
func TestV1LintersExclusionsMatchGolangciLint(t *testing.T) {
	const head = "linters:\n  disable-all: true\n  enable: [gochecknoinits]\n  exclusions:\n"
	tests := []struct {
		name, cfg string
		want      []string
		invalid   bool
	}{
		{"paths drops a directory", "    paths: [\"^a/\"]\n", []string{"b/f.go", "c/f.go"}, false},
		{"a rule with linters and path", "    rules:\n      - linters: [gochecknoinits]\n        path: \"^b/\"\n", []string{"a/f.go", "c/f.go"}, false},
		{"a rule with linters and text", "    rules:\n      - linters: [gochecknoinits]\n        text: \"init\"\n", nil, false},
		{"a rule with path-except", "    rules:\n      - path-except: \"^a/\"\n        linters: [gochecknoinits]\n", []string{"a/f.go"}, false},
		{"rule text folds case", "    rules:\n      - linters: [gochecknoinits]\n        text: \"DON.T USE\"\n", nil, false},
		{"rule text keeps case with exclude-case-sensitive", "    rules:\n      - linters: [gochecknoinits]\n        text: \"DON.T USE\"\nissues:\n  exclude-case-sensitive: true\n", []string{"a/f.go", "b/f.go", "c/f.go"}, false},
		{"a rule with one field is refused", "    rules:\n      - path: \"^b/\"\n", nil, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n", ".golangci.yml": head + tc.cfg}
			for _, d := range []string{"a", "b", "c"} {
				files[d+"/f.go"] = "package p\n\nfunc init() {}\n"
			}
			vxlinttest.Write(t, dir, files)
			out, errOut, err := lintIn(dir, "-no-cache", "-delegate=false", "-typed-engine", "off", "-format", "json")
			if tc.invalid {
				if !vxlinttest.Failed(err) || !strings.Contains(err.Error()+errOut, "at least 2 of (text, source, path[-except], linters) should be set") {
					t.Fatalf("want the golangci-lint config error, got %v: %s", err, errOut)
				}
				return
			}
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			got := reportedFiles(t, dir, out)
			sort.Strings(got)
			if strings.Join(got, " ") != strings.Join(tc.want, " ") {
				t.Errorf("reported files:\n got %v\nwant %v", got, tc.want)
			}
		})
	}
}
