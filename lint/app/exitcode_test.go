package app_test

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

func peerExitCodes(t *testing.T) [][2]string {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "exitcode", "peer.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var rows [][2]string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := sc.Text(); line != "" && !strings.HasPrefix(line, "#") {
			value, status, _ := strings.Cut(line, "\t")
			rows = append(rows, [2]string{value, status})
		}
	}
	return rows
}

func mainIn(dir string, args ...string) int {
	return app.Tool{}.Main("vxlint", append(args, dir), io.Discard, io.Discard)
}

func TestIssuesExitCodeExitsAsGolangciLint(t *testing.T) {
	for _, row := range peerExitCodes(t) {
		t.Run(row[0], func(t *testing.T) {
			want, err := strconv.Atoi(row[1])
			if err != nil {
				t.Fatal(err)
			}
			dir := module(t)
			if err := os.Remove(filepath.Join(dir, ".vxlint.yml")); err != nil {
				t.Fatal(err)
			}
			vxlinttest.Write(t, dir, map[string]string{
				".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nrun:\n  issues-exit-code: " + row[0] + "\n",
				"init.go":       "package m\n\nfunc init() {}\n",
			})
			if got := mainIn(dir) & 0xff; got != want {
				t.Fatalf("exit status %d, want %d (golangci-lint 2.15.0 exits %s)", got, want, row[1])
			}
		})
	}
}

func TestIssuesExitCodeLeavesACleanRunAtZero(t *testing.T) {
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\nrun:\n  issues-exit-code: 5\n"})
	if got := mainIn(dir); got != 0 {
		t.Fatalf("exit status %d, want 0", got)
	}
}

func TestIssuesExitCodeHoldsWithoutTheDelegate(t *testing.T) {
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, dogsled]\nrun:\n  issues-exit-code: 5\n",
		"init.go":       "package m\n\nfunc init() {}\n",
	})
	if got := mainIn(dir, "-delegate=false"); got != 5 {
		t.Fatalf("exit status %d, want 5", got)
	}
}

func TestIssuesExitCodeWithADelegatedLinterWithFindings(t *testing.T) {
	if _, err := exec.LookPath("golangci-lint"); testing.Short() || err != nil {
		t.Skip("golangci-lint is not installed")
	}
	dir := module(t)
	vxlinttest.Write(t, dir, map[string]string{
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, dogsled]\nrun:\n  issues-exit-code: 5\n",
		"init.go":       "package m\n\nfunc init() {}\n",
		"blank.go":      "package m\n\nfunc four() (int, int, int, int) { return 1, 2, 3, 4 }\n\nfunc Blank() int { _, _, _, x := four(); return x }\n",
	})
	var out, errOut strings.Builder
	if got := (app.Tool{}).Main("vxlint", []string{dir}, &out, &errOut); got != 5 {
		t.Fatalf("exit status %d, want 5: %s", got, errOut.String())
	}
	if !strings.Contains(out.String(), "3 blank identifiers") {
		t.Fatalf("stdout %q lacks the dogsled finding", out.String())
	}
}
