package app_test

import (
	"sort"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

// TestV1ExcludeDirsUseDefaultMatchesGolangciLint compares the files vxlint reports with the ones golangci-lint 1.64.8 reported on the same tree.
func TestV1ExcludeDirsUseDefaultMatchesGolangciLint(t *testing.T) {
	const head = "linters:\n  disable-all: true\n  enable: [gochecknoinits]\nissues:\n  max-same-issues: 0\n"
	const src = "package p\n\nfunc init() {}\n"
	files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.24\n"}
	shown := []string{"a/f.go", "c/vendor.go", "example/f.go", "examples.go", "my_vendor/f.go", "thirdparty/f.go", "vendor.go", "vendorx/f.go", "x/Godeps_x/f.go"}
	hidden := []string{"Godeps/f.go", "a/examples/b/f.go", "builtin/f.go", "examples/f.go", "third_party/f.go", "vendor/f.go", "x/vendor/f.go"}
	for _, f := range append(append([]string{}, shown...), hidden...) {
		files[f] = src
	}
	tests := []struct {
		name, issues string
		want         []string
	}{
		{"default hides the six directory names", "", shown},
		{"true is the default", "  exclude-dirs-use-default: true\n", shown},
		{"false keeps every directory", "  exclude-dirs-use-default: false\n", append(append([]string{}, shown...), hidden...)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			vxlinttest.Write(t, dir, files)
			vxlinttest.Write(t, dir, map[string]string{".golangci.yml": head + tc.issues})
			out, errOut, err := lintIn(dir, "-no-cache", "-delegate=false", "-typed-engine", "off", "-format", "json")
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			got := reportedFiles(t, dir, out)
			want := append([]string{}, tc.want...)
			sort.Strings(got)
			sort.Strings(want)
			if strings.Join(got, " ") != strings.Join(want, " ") {
				t.Errorf("reported files:\n got %v\nwant %v", got, want)
			}
		})
	}
}
