package app_test

import (
	"bytes"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

var nolintInitFiles = map[string]string{"clean.go": "package m\n\nfunc f() {} //nolint:bogus\n", "bare.go": "package m\n\n//nolint:zzz\nfunc h() {} //nolint\n", "lead.go": "package m\n\nfunc k() {} // nolint:yyy\n", "a.go": "package m\n\nfunc init() {} //nolint:no-init\n\nfunc g() {} //nolint:other,gochecknoinits // why\n", "b.go": "package m\n\nfunc init() {} //nolint:gochecknoinits,max-line-length\n"}

var nolintNameCases = []struct {
	name, config, stdout, stderr string
	files                        map[string]string
}{
	{
		name:   "unknown names keep the finding",
		config: "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n",
		files:  nolintInitFiles,
		stdout: `a.go:3:1: don't use ` + "`" + `init` + "`" + ` function (gochecknoinits)
func init() {} //nolint:no-init
^
1 issues:
* gochecknoinits: 1
`,
		stderr: `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: max-line-length, no-init, other"
`,
	},
	{
		name:   "nolintlint skips unknown names",
		config: "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits, nolintlint]\n",
		files:  nolintInitFiles,
		stdout: `a.go:3:1: don't use ` + "`" + `init` + "`" + ` function (gochecknoinits)
func init() {} //nolint:no-init
^
a.go:5:13: directive ` + "`" + `//nolint:other,gochecknoinits // why` + "`" + ` is unused for linter "gochecknoinits" (nolintlint)
func g() {} //nolint:other,gochecknoinits // why
            ^
bare.go:4:13: directive ` + "`" + `//nolint` + "`" + ` is unused (nolintlint)
func h() {} //nolint
            ^
lead.go:3:13: directive ` + "`" + `// nolint:yyy` + "`" + ` should be written without leading space as ` + "`" + `//nolint:yyy` + "`" + ` (nolintlint)
func k() {} // nolint:yyy
            ^
4 issues:
* gochecknoinits: 1
* nolintlint: 3
`,
		stderr: `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: max-line-length, no-init, other, yyy, zzz"
`,
	},
	{
		name:   "a list with all adds no unknown name",
		config: "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n",
		files:  map[string]string{"a.go": "package m\n\nfunc init() {} //nolint:all,bogus\n\nfunc f() {} //nolint:early\n\nfunc init() {} //nolint:bogus,all\n\nfunc g() {} //nolint:late\n\nfunc init() {}\n", "b.go": "package m\n\nfunc init() {} //nolint:x,all,y\n"},
		stdout: "a.go:11:1: don't use `init` function (gochecknoinits)\nfunc init() {}\n^\n1 issues:\n* gochecknoinits: 1\n",
		stderr: "",
	},
	{
		name:   "names after a reset are kept",
		config: "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n",
		files:  map[string]string{"a.go": "package m\n\nfunc init() {} //nolint:early,all\n", "b.go": "package m\n\nfunc init() {} //nolint:late\n"},
		stdout: "b.go:3:1: don't use `init` function (gochecknoinits)\nfunc init() {} //nolint:late\n^\n1 issues:\n* gochecknoinits: 1\n",
		stderr: "level=warning msg=\"[runner/nolint_filter] Found unknown linters in //nolint directives: late\"\n",
	},
	{
		name:   "typed linters",
		config: "version: \"2\"\nlinters:\n  default: none\n  enable: [govet, staticcheck, gochecknoinits, nolintlint]\n",
		files: map[string]string{"a.go": `package m

import (
	"fmt"
	"strings"
)

func init() {} //nolint:no-init

func A() { fmt.Printf("%d", "x") } //nolint:printf

func B() { fmt.Printf("%d", "x") } //nolint:govet

func C() bool { return strings.Index("a", "b") == -1 } //nolint:S1003

func D() bool { return strings.Index("a", "b") == -1 } //nolint:staticcheck

func E() {} //nolint:no-init // reason

func F() {} //nolint:gochecknoinits
`},
		stdout: `a.go:8:1: don't use ` + "`" + `init` + "`" + ` function (gochecknoinits)
func init() {} //nolint:no-init
^
a.go:10:24: printf: fmt.Printf format %d has arg "x" of wrong type string (govet)
func A() { fmt.Printf("%d", "x") } //nolint:printf
                       ^
a.go:20:13: directive ` + "`" + `//nolint:gochecknoinits` + "`" + ` is unused for linter "gochecknoinits" (nolintlint)
func F() {} //nolint:gochecknoinits
            ^
a.go:12:23: SA5009: Printf format %d has arg #1 of wrong type string (staticcheck)
func B() { fmt.Printf("%d", "x") } //nolint:govet
                      ^
a.go:14:24: S1003: should use !strings.Contains("a", "b") instead (staticcheck)
func C() bool { return strings.Index("a", "b") == -1 } //nolint:S1003
                       ^
5 issues:
* gochecknoinits: 1
* govet: 1
* nolintlint: 1
* staticcheck: 2
`,
		stderr: `level=warning msg="[runner/nolint_filter] Found unknown linters in //nolint directives: no-init, printf, s1003"
`,
	},
}

func TestGolangciNolintNamesMatchThePeer(t *testing.T) {
	if testing.Short() {
		t.Skip("runs the typed host")
	}
	peer := peerGolangci215(t)
	for _, c := range nolintNameCases {
		t.Run(c.name, func(t *testing.T) {
			dir := t.TempDir()
			files := map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".golangci.yml": c.config}
			for k, v := range c.files {
				files[k] = v
			}
			vxlinttest.Write(t, dir, files)
			t.Chdir(dir)
			cache := t.TempDir()
			for _, run := range []string{"cold", "warm"} {
				var out, errOut bytes.Buffer
				err := app.Tool{Host: typedhost.Host{}}.Lint([]string{"-cache-dir", cache, "./..."}, &out, &errOut)
				if !found(err) || out.String() != c.stdout || errOut.String() != c.stderr {
					t.Fatalf("%s run: err %v\nstdout:\n%s\nwant:\n%s\nstderr:\n%s\nwant:\n%s", run, err, out.String(), c.stdout, errOut.String(), c.stderr)
				}
			}
			if peer == "" {
				return
			}
			cmd := exec.CommandContext(t.Context(), peer, "run", "--allow-parallel-runners", "./...")
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GOLANGCI_LINT_CACHE="+t.TempDir())
			var out, errOut bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errOut
			_ = cmd.Run()
			if out.String() != c.stdout || errOut.String() != c.stderr {
				t.Fatalf("golangci-lint 2.15.0 changed:\nstdout:\n%s\nstderr:\n%s", out.String(), errOut.String())
			}
		})
	}
}

func TestNativeConfigReadsVxlintIDsInNolint(t *testing.T) {
	dir := t.TempDir()
	vxlinttest.Write(t, dir, map[string]string{"go.mod": "module example.com/m\n\ngo 1.22\n", ".vxlint.yml": "rules: {no-init: error}\n", "a.go": "package m\n\nfunc init() {} //nolint:no-init\n\nfunc init() {} //nolint:gochecknoinits\n"})
	if out, errOut, err := lintIn(dir, "-rules", "no-init"); err != nil || out != "" || strings.Contains(errOut, "unknown linters") {
		t.Fatalf("got %q %q %v", out, errOut, err)
	}
}

func peerGolangci215(t *testing.T) string {
	t.Helper()
	path := os.Getenv("VXC_GOLANGCI_2_15")
	if path == "" {
		path, _ = exec.LookPath("golangci-lint")
	}
	if path == "" {
		return ""
	}
	v, err := exec.CommandContext(t.Context(), path, "version").Output()
	if err != nil || !strings.Contains(string(v), "has version 2.15.0") {
		return ""
	}
	return path
}
