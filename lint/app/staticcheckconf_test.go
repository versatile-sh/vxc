package app_test

import (
	"os/exec"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func stylecheckFindings(out string) int {
	return strings.Count(out, "ST1003")
}

func TestGolangciConfigNeverReadsStaticcheckConf(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); testing.Short() || err != nil {
		t.Skip("golangci-lint is not installed")
	}
	const head = "version: \"2\"\nlinters:\n  default: none\n  enable: [staticcheck]\n"
	cases := []struct{ name, config string }{
		{"a checks-only block", head + "  settings:\n    staticcheck:\n      checks: [ST1003]\n"},
		{"checks with an initialisms setting", head + "  settings:\n    staticcheck:\n      checks: [ST1003]\n      initialisms: [HTTP]\n"},
		{"every check", head + "  settings:\n    staticcheck:\n      checks: [all]\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t)
			vxlinttest.Write(t, dir, map[string]string{
				".golangci.yml":    c.config,
				"staticcheck.conf": "initialisms = [\"API\"]\n",
				"http.go":          "package m\n\nfunc ServeHttp() {}\n",
			})
			out, errOut, err := lint("-delegate=false", "-no-cache", dir)
			if vxlinttest.Failed(err) {
				t.Fatalf("%v: %s", err, errOut)
			}
			got, want := stylecheckFindings(out), stylecheckFindings(vxlinttest.PeerRun(t, dir))
			if got != want {
				t.Fatalf("golangci-lint reports %d ST1003 findings, vxlint %d: %s", want, got, out)
			}
		})
	}
}
