package app_test

import (
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func capOrderPositions(out string) []string {
	var at []string
	for l := range strings.SplitSeq(out, "\n") {
		if parts := strings.SplitN(l, ":", 4); len(parts) == 4 && strings.HasSuffix(parts[0], ".go") {
			at = append(at, strings.Join(parts[:3], ":"))
		}
	}
	slices.Sort(at)
	return at
}

func TestCapsKeepThePeersOrderInsideAPackage(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host")
	}
	dir := t.TempDir()
	write(t, dir, map[string]string{
		"go.mod":    "module ex\n\ngo 1.26\n",
		"a.go":      "package ex\n\nfunc A() []string { return []string{\"zzzz\", \"zzzz\", \"zzzz\"} }\n",
		"b.go":      "package ex\n\nfunc B() []string { return []string{\"bbbb\", \"bbbb\", \"bbbb\"} }\n",
		"b_test.go": "package ex\n\nfunc T() []string { return []string{\"aaaa\", \"aaaa\", \"aaaa\"} }\n",
		"c.go":      "package ex\n\nfunc g(a, b int) int { return a + b }\n\nfunc C() int {\n\tx := 0\n\tx = 5 * x\n\treturn g(x, 42)\n}\n",
		"d.go":      "package ex\n\nfunc D() int { return g(g(88, 1), 77) }\n",
	})
	_, lookErr := exec.LookPath("golangci-lint")
	for _, tc := range []struct {
		name, linter, issues string
		want                 []string
	}{
		{"goconst 1", "goconst", "issues:\n  max-issues-per-linter: 1\n", []string{"b_test.go:3:37"}},
		{"goconst 2", "goconst", "issues:\n  max-issues-per-linter: 2\n", []string{"b.go:3:37", "b_test.go:3:37"}},
		{"mnd 1", "mnd", "issues:\n  max-issues-per-linter: 1\n", []string{"c.go:8:14"}},
		{"mnd default limits", "mnd", "", []string{"c.go:7:6", "c.go:8:14", "d.go:3:35"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [" + tc.linter + "]\n" + tc.issues})
			t.Chdir(dir)
			var out, errOut strings.Builder
			if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-delegate=false", "-no-cache", "."}, &out, &errOut); failed(err) {
				t.Fatalf("vxlint: %v\n%s", err, errOut.String())
			}
			if got := capOrderPositions(out.String()); !slices.Equal(got, tc.want) {
				t.Errorf("got %v want %v", got, tc.want)
			}
			if lookErr != nil {
				return
			}
			if peer := capOrderPositions(peerRun(t, dir)); !slices.Equal(peer, tc.want) {
				t.Errorf("golangci-lint 2.16.0 keeps %v want %v", peer, tc.want)
			}
		})
	}
}
