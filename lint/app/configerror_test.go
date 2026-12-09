package app_test

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
)

type configCase struct {
	file, text, note string
	status           int
}

func configCases(t *testing.T) []configCase {
	t.Helper()
	f, err := os.Open(filepath.Join("testdata", "configerror", "cases.txt"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []configCase
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "\t")
		if len(cols) != 4 {
			t.Fatalf("cases.txt: %q has %d columns, want 4", line, len(cols))
		}
		status, err := strconv.Atoi(cols[1])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, configCase{file: cols[0], status: status, text: cols[2], note: cols[3]})
	}
	return out
}

func peerStatus(t *testing.T, peer string) int {
	t.Helper()
	first, _, _ := strings.Cut(peer, "\n")
	_, code, ok := strings.Cut(first, "; exit ")
	n, err := strconv.Atoi(code)
	if !ok || err != nil {
		t.Fatalf("peer header %q has no exit status", first)
	}
	return n
}

func TestGolangciConfigErrorsExitAsGolangciLint(t *testing.T) {
	_, lookErr := exec.LookPath("golangci-lint")
	cases := configCases(t)
	peers, _ := filepath.Glob(filepath.Join("testdata", "configerror", "*.peer"))
	if len(peers) != len(cases) {
		t.Fatalf("%d recorded peer outputs, %d cases", len(peers), len(cases))
	}
	for _, c := range cases {
		t.Run(c.file, func(t *testing.T) {
			if c.note == "delegate" && (testing.Short() || lookErr != nil) {
				t.Skip("golangci-lint is not installed")
			}
			body, err := os.ReadFile(filepath.Join("testdata", "configerror", c.file))
			if err != nil {
				t.Fatal(err)
			}
			peerOut, err := os.ReadFile(filepath.Join("testdata", "configerror", c.file+".peer"))
			if err != nil {
				t.Fatal(err)
			}
			peer := peerStatus(t, string(peerOut))
			if !strings.HasPrefix(c.note, "divergence") && c.status != peer {
				t.Fatalf("cases.txt wants exit %d, golangci-lint 2.15.0 exited %d", c.status, peer)
			}
			if c.text != "-" && !strings.Contains(string(peerOut), c.text) {
				t.Fatalf("golangci-lint's output lacks %q", c.text)
			}
			name := ".golangci" + filepath.Ext(c.file)
			for _, args := range [][]string{nil, {"-config", name}} {
				dir := t.TempDir()
				vxlinttest.Write(t, dir, map[string]string{"go.mod": "module m\n\ngo 1.24\n", "init.go": "package m\n\nfunc init() {}\n", name: string(body)})
				if c.file == "unreadable.yml" {
					if err := os.Chmod(filepath.Join(dir, name), 0); err != nil {
						t.Fatal(err)
					}
				}
				if len(args) > 0 {
					args = []string{"-config", filepath.Join(dir, name)}
				}
				var errOut strings.Builder
				got := app.Tool{}.Main("vxlint", append(append(args, "-typed-engine", "off"), dir), &strings.Builder{}, &errOut)
				if got != c.status {
					t.Errorf("%v: exit status %d, want %d (golangci-lint 2.15.0 exits %d): %s", args, got, c.status, peer, errOut.String())
				}
				if c.text != "-" && !strings.Contains(errOut.String(), c.text) {
					t.Errorf("%v: stderr %q lacks golangci-lint's %q", args, errOut.String(), c.text)
				}
			}
		})
	}
}

func TestGolangciConfigErrorAtTheModuleRootExits3(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{
		"go.mod":        "module m\n\ngo 1.24\n",
		"sub/init.go":   "package sub\n\nfunc init() {}\n",
		".golangci.yml": "version: \"2\"\nrun:\n  timeout: abc\n",
	})
	var errOut strings.Builder
	if got := (app.Tool{}).Main("vxlint", []string{filepath.Join(dir, "sub")}, &strings.Builder{}, &errOut); got != 3 {
		t.Fatalf("exit status %d, want 3: %s", got, errOut.String())
	}
}

func TestVxlintConfigErrorStillExits2(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module m\n\ngo 1.24\n", "m.go": "package m\n", ".vxlint.yml": "rules: [\n"})
	if got := (app.Tool{}).Main("vxlint", []string{dir}, &strings.Builder{}, &strings.Builder{}); got != 2 {
		t.Fatalf("exit status %d, want 2", got)
	}
}

func TestBrokenYAMLUnderAnotherNameExits3AsGolangciLint(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module m\n\ngo 1.24\n", "init.go": "package m\n\nfunc init() {}\n", "custom.yml": "linters: [\n"})
	var errOut strings.Builder
	if got := (app.Tool{}).Main("vxlint", []string{"-config", filepath.Join(dir, "custom.yml"), "-typed-engine", "off", dir}, &strings.Builder{}, &errOut); got != 3 {
		t.Fatalf("exit status %d, want 3 (golangci-lint 2.15.0 exits 3): %s", got, errOut.String())
	}
}
