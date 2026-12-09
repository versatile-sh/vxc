package peercaps_test

import (
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func capVariantModule(t *testing.T) string {
	t.Helper()
	n := 0
	body := func(pkg string) string {
		n++
		return fmt.Sprintf("package %s\n\nfunc F%d() int { x := 1; x = 2; return x }\n", pkg, n)
	}
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":        "module ex\n\ngo 1.22\n",
		"root.go":       body("ex"),
		"root_test.go":  body("ex"),
		"a/f.go":        body("a"),
		"a/f_test.go":   body("a"),
		"b/f.go":        body("b"),
		"b/f_test.go":   body("b_test"),
		"b/y/f.go":      body("y"),
		"b/y/f_test.go": body("y"),
		"b-x/f.go":      body("bx"),
		"c/f.go":        body("c"),
		"c/c_test.go":   body("c"),
		"c/x_test.go":   body("c_test"),
		"d/f.go":        body("d"),
		"e/f.go":        body("e"),
	}
	vxlinttest.Write(t, dir, files)
	return dir
}

var capVariantOrder = []string{
	"b/f.go", "b-x/f.go", "d/f.go", "e/f.go", "root.go", "root_test.go", "a/f.go", "a/f_test.go", "b/f_test.go",
	"b/y/f.go", "b/y/f_test.go", "c/f.go", "c/c_test.go", "c/x_test.go",
}

func capVariantRun(t *testing.T, dir, issues string) []string {
	t.Helper()
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [ineffassign]\nissues:\n  uniq-by-line: false\n" + issues})
	t.Chdir(dir)
	var out, errOut strings.Builder
	if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-delegate=false", "-no-cache", "."}, &out, &errOut); vxlinttest.Failed(err) {
		t.Fatalf("vxlint: %v\n%s", err, errOut.String())
	}
	var files []string
	for _, l := range strings.Split(out.String(), "\n") {
		if f, _, ok := strings.Cut(l, ":"); ok && strings.HasSuffix(f, ".go") {
			files = append(files, f)
		}
	}
	slices.Sort(files)
	return files
}

func TestCapsKeepThePeersPackageOrder(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host")
	}
	dir := capVariantModule(t)
	_, lookErr := exec.LookPath("golangci-lint")
	for _, key := range []string{"max-issues-per-linter", "max-same-issues"} {
		for n := 1; n <= len(capVariantOrder); n++ {
			t.Run(fmt.Sprint(key, " ", n), func(t *testing.T) {
				cfg := fmt.Sprintf("  %s: %d\n", key, n)
				if key == "max-issues-per-linter" {
					cfg += "  max-same-issues: 0\n"
				} else {
					cfg += "  max-issues-per-linter: 0\n"
				}
				want := slices.Clone(capVariantOrder[:n])
				slices.Sort(want)
				if got := capVariantRun(t, dir, cfg); !slices.Equal(got, want) {
					t.Fatalf("got %v want %v", got, want)
				}
				if lookErr != nil {
					return
				}
				var peer []string
				for _, l := range strings.Split(vxlinttest.PeerRun(t, dir), "\n") {
					if f, _, ok := strings.Cut(l, ":"); ok && strings.HasSuffix(f, ".go") {
						peer = append(peer, f)
					}
				}
				slices.Sort(peer)
				if !slices.Equal(peer, want) {
					t.Fatalf("golangci-lint 2.15.0 keeps %v want %v", peer, want)
				}
			})
		}
	}
}
