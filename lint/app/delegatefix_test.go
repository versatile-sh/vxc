package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func TestDelegatedGolangciLintNeverRewritesFilesWithIssuesFix(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); err != nil {
		if os.Getenv("VXC_SKIP_GOLANGCI_TESTS") != "" {
			t.Skip("golangci-lint is not installed and VXC_SKIP_GOLANGCI_TESTS is set")
		}
		t.Fatal("golangci-lint is not installed: install golangci-lint 2.15.0, or set VXC_SKIP_GOLANGCI_TESTS=1")
	}
	const unformatted = "package m\n\nfunc F()  {\n}\n"
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		"a.go":          unformatted,
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gofmt]\nissues:\n  fix: true\n",
	})
	t.Chdir(dir)
	var out, errOut bytes.Buffer
	err := app.Tool{}.Lint([]string{"-no-cache", "-config", ".golangci.yml", "./..."}, &out, &errOut)
	if vxlinttest.Failed(err) {
		t.Fatalf("%v: %s", err, errOut.String())
	}
	got, rerr := os.ReadFile(filepath.Join(dir, "a.go"))
	if rerr != nil {
		t.Fatal(rerr)
	}
	if string(got) != unformatted {
		t.Fatalf("a.go was rewritten to %q; stderr %s", got, errOut.String())
	}
	if !strings.Contains(out.String(), "a.go") || !strings.Contains(out.String(), "gofmt") || !found(err) {
		t.Fatalf("want the gofmt finding on a.go, got %v:\n%s%s", err, out.String(), errOut.String())
	}
	if !strings.Contains(errOut.String(), "issues.fix is not applied") {
		t.Fatalf("stderr lacks the issues.fix note: %s", errOut.String())
	}
}
