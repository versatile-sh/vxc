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

const capRelatedSrc = "package p\n\nimport \"os\"\n\ntype myErr struct{}\n\nfunc (*myErr) Error() string { return \"x\" }\n\nfunc newErr() error {\n\tvar p *myErr\n\tif len(os.Args) > 5 {\n\t\tprintln(\"many\")\n\t}\n\treturn p\n}\n\nfunc newErr2() error {\n\tvar p *myErr\n\tif len(os.Args) > 5 {\n\t\tprintln(\"many\")\n\t}\n\treturn p\n}\n\nfunc D1() bool { return newErr() == nil }\n\nfunc D2() bool { return newErr2() == nil }\n"

func TestMaxIssuesPerLinterCutsRelatedEntriesInEmissionOrder(t *testing.T) {
	const (
		callee1 = "p/a.go:9:6: SA4023(related information): example.com/rel/p.newErr never returns a nil interface value"
		main1   = "p/a.go:25:25: SA4023: this comparison is never true"
		lhs1    = "p/a.go:25:25: SA4023(related information): the lhs of the comparison is the 1st return value of this function call"
		main2   = "p/a.go:27:25: SA4023: this comparison is never true"
		lhs2    = "p/a.go:27:25: SA4023(related information): the lhs of the comparison is the 1st return value of this function call"
		callee2 = "p/a.go:17:6: SA4023(related information): example.com/rel/p.newErr2 never returns a nil interface value"
	)
	want := map[int][]string{
		1: {main1},
		2: {main1, lhs1},
		3: {callee1, main1, lhs1},
		4: {callee1, main1, lhs1, main2},
		5: {callee1, main1, lhs1, main2, lhs2},
		6: {callee1, callee2, main1, lhs1, main2, lhs2},
	}
	for n := 1; n <= 6; n++ {
		t.Run(fmt.Sprint("cap ", n), func(t *testing.T) {
			if testing.Short() {
				t.Skip("runs the typed host")
			}
			dir := t.TempDir()
			cfg := fmt.Sprintf("version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\nissues:\n  uniq-by-line: false\n  max-same-issues: 0\n  max-issues-per-linter: %d\n", n)
			vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/rel\n\ngo 1.22\n", "p/a.go": capRelatedSrc, ".golangci.yml": cfg})
			t.Chdir(dir)
			var out, errOut strings.Builder
			err := app.Tool{Host: typedhost.Host{}}.Lint([]string{"-format", "text", "-delegate=false", "-no-cache", "."}, &out, &errOut)
			if vxlinttest.Failed(err) {
				t.Fatalf("vxlint: %v\n%s", err, errOut.String())
			}
			var got []string
			for _, l := range strings.Split(out.String(), "\n") {
				if strings.HasPrefix(l, "p/") {
					got = append(got, l)
				}
			}
			if strings.Join(got, "\n") != strings.Join(want[n], "\n") {
				t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want[n], "\n"))
			}
			if _, err := exec.LookPath("golangci-lint"); err != nil {
				return
			}
			var peer []string
			for _, l := range strings.Split(vxlinttest.PeerRun(t, dir), "\n") {
				if strings.HasPrefix(l, "p/") {
					peer = append(peer, strings.TrimSuffix(l, " (staticcheck)"))
				}
			}
			if strings.Join(peer, "\n") != strings.Join(want[n], "\n") {
				t.Fatalf("golangci-lint 2.15.0 prints\n%s\nwant\n%s", strings.Join(peer, "\n"), strings.Join(want[n], "\n"))
			}
		})
	}
}

func TestDefaultCapKeepsTheSameEntriesAsThePeer(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); testing.Short() || err != nil {
		t.Skip("golangci-lint is not installed")
	}
	src := strings.Split(capRelatedSrc, "func D1")[0]
	for i := range 30 {
		src += fmt.Sprintf("func D%d() bool { return newErr() == nil }\n\n", i)
	}
	dir := t.TempDir()
	cfg := "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\nissues:\n  uniq-by-line: false\n  max-same-issues: 0\n"
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/rel\n\ngo 1.22\n", "p/a.go": src, ".golangci.yml": cfg})
	t.Chdir(dir)
	var out, errOut strings.Builder
	if err := (app.Tool{Host: typedhost.Host{}}).Lint([]string{"-format", "text", "-delegate=false", "-no-cache", "."}, &out, &errOut); vxlinttest.Failed(err) {
		t.Fatalf("vxlint: %v\n%s", err, errOut.String())
	}
	var got, peer []string
	for _, l := range strings.Split(out.String(), "\n") {
		if strings.HasPrefix(l, "p/") {
			got = append(got, l)
		}
	}
	for _, l := range strings.Split(vxlinttest.PeerRun(t, dir), "\n") {
		if strings.HasPrefix(l, "p/") {
			peer = append(peer, strings.TrimSuffix(l, " (staticcheck)"))
		}
	}
	slices.Sort(got)
	slices.Sort(peer)
	if len(peer) != 50 || strings.Join(got, "\n") != strings.Join(peer, "\n") {
		t.Fatalf("vxlint prints %d lines, golangci-lint %d; first difference\n%s\n%s", len(got), len(peer), strings.Join(got, "\n"), strings.Join(peer, "\n"))
	}
}
