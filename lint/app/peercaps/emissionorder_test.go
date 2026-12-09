package peercaps_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

const emissionSrc = "package p\n\ntype T struct {\n\tA string `json:\"a,string,string\" json:\"b\"`\n\tB string `json:\"a,string,string\" json:\"b\"`\n\tC string `json:\"a\" xml:\"a,attr,attr\"`\n}\n"

func TestSamePositionFindingsKeepTheAnalyzersEmissionOrder(t *testing.T) {
	const (
		dup4 = "p/a.go:4:11: SA5008: duplicate struct tag \"json\""
		opt4 = "p/a.go:4:11: SA5008: duplicate appearance of `string` tag option"
		dup5 = "p/a.go:5:11: SA5008: duplicate struct tag \"json\""
		opt5 = "p/a.go:5:11: SA5008: duplicate appearance of `string` tag option"
		xml6 = "p/a.go:6:11: SA5008: invalid XML tag: duplicate option \"attr\""
	)
	cases := []struct {
		name, settings string
		want           []string
	}{
		{"uniq-by-line off", "uniq-by-line: false\n  max-same-issues: 0\n", []string{dup4, opt4, dup5, opt5, xml6}},
		{"uniq-by-line on", "uniq-by-line: true\n  max-same-issues: 0\n", []string{dup4, dup5, xml6}},
		{"max-same-issues 1", "uniq-by-line: false\n  max-same-issues: 1\n", []string{dup4, opt4, xml6}},
		{"max-issues-per-linter 1", "uniq-by-line: false\n  max-same-issues: 0\n  max-issues-per-linter: 1\n", []string{dup4}},
		{"max-issues-per-linter 3", "uniq-by-line: false\n  max-same-issues: 0\n  max-issues-per-linter: 3\n", []string{dup4, opt4, dup5}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if testing.Short() {
				t.Skip("runs the typed host")
			}
			dir := t.TempDir()
			cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\nissues:\n  " + c.settings
			vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/o\n\ngo 1.22\n", "p/a.go": emissionSrc, ".golangci.yml": cfg})
			t.Chdir(dir)
			for _, cache := range []string{"-no-cache", "", ""} {
				args := []string{"-delegate=false", "."}
				if cache != "" {
					args = append([]string{cache}, args...)
				}
				var out, errOut strings.Builder
				if err := (app.Tool{Host: typedhost.Host{}}).Lint(args, &out, &errOut); vxlinttest.Failed(err) {
					t.Fatalf("vxlint %v: %v\n%s", args, err, errOut.String())
				}
				if got := linesOf(out.String(), "p/"); strings.Join(got, "\n") != strings.Join(c.want, "\n") {
					t.Fatalf("vxlint %v prints\n%s\nwant\n%s", args, strings.Join(got, "\n"), strings.Join(c.want, "\n"))
				}
			}
			if _, err := exec.LookPath("golangci-lint"); err != nil {
				return
			}
			var peer []string
			for _, l := range linesOf(vxlinttest.PeerRun(t, dir), "p/") {
				peer = append(peer, strings.TrimSuffix(l, " (staticcheck)"))
			}
			if strings.Join(peer, "\n") != strings.Join(c.want, "\n") {
				t.Fatalf("golangci-lint 2.15.0 prints\n%s\nwant\n%s", strings.Join(peer, "\n"), strings.Join(c.want, "\n"))
			}
		})
	}
}

func linesOf(out, prefix string) []string {
	var got []string
	for _, l := range strings.Split(out, "\n") {
		if strings.HasPrefix(l, prefix) {
			got = append(got, strings.TrimSuffix(l, " (staticcheck)"))
		}
	}
	return got
}
