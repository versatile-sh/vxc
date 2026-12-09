package app_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/internal/vxlinttest"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

const govetOnly = "version: \"2\"\nlinters:\n  default: none\n  enable: [govet]\n"

func TestExitStatusMatchesGolangciLint(t *testing.T) {
	mod := "module example.com/m\n\ngo 1.22\n"
	noGoFiles := "level=error msg=\"Running error: context loading failed: no go files to analyze: running `go mod tidy` may solve the problem\"\n"
	cases := []struct {
		name      string
		files     map[string]string
		args      []string
		cwd       string
		golangci  int
		want      int
		stdout    string
		stderr    string
		divergent string
	}{
		{
			name:     "a module with no Go files",
			files:    map[string]string{"go.mod": mod, "README.md": "hi\n", ".golangci.yml": govetOnly},
			golangci: 5, want: 5, stdout: "", stderr: noGoFiles,
		},
		{
			name:     "a module with no Go files and no config",
			files:    map[string]string{"go.mod": mod, "README.md": "hi\n"},
			golangci: 5, want: 5, stdout: "", stderr: noGoFiles,
		},
		{
			name:     "a module with no Go files and a vxlint config",
			files:    map[string]string{"go.mod": mod, "README.md": "hi\n", ".vxlint.yml": "rules: {}\n"},
			golangci: 5, want: 5, stdout: "", stderr: "no Go files found under .\n",
		},
		{
			name:     "every Go file excluded by build constraints, no config",
			files:    map[string]string{"go.mod": mod, "x.go": "//go:build ignore\n\npackage m\n"},
			golangci: 5, want: 5, stdout: "", stderr: noGoFiles,
		},
		{
			name:     "every Go file excluded by build constraints, a typed linter",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "x.go": "//go:build ignore\n\npackage m\n"},
			golangci: 5, want: 5, stdout: "", stderr: noGoFiles,
		},
		{
			name:     "every Go file excluded by build constraints, a syntax linter",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gochecknoinits]\n", "x.go": "//go:build ignore\n\npackage m\n"},
			golangci: 5, want: 5, stdout: "", stderr: noGoFiles,
		},
		{
			name:     "two package names in the linted directory",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "a.go": "package a\n", "b.go": "package b\n"},
			golangci: 1, want: 1, stderr: "",
			stdout: "a.go:1: : found packages a (a.go) and b (b.go) in (typecheck)\npackage a\n1 issues:\n* typecheck: 1\n",
		},
		{
			name:     "two package names in a subdirectory",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "ok/ok.go": "package ok\n\nfunc Missing() {}\n", "mix/a.go": "package a\n", "mix/b.go": "package b\n"},
			golangci: 1, want: 1, stderr: "",
			stdout: "mix/a.go:1: : found packages a (a.go) and b (b.go) in mix (typecheck)\npackage a\n1 issues:\n* typecheck: 1\n",
		},
		{
			name:     "two package names, run from their directory",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "ok/ok.go": "package ok\n\nfunc Missing() {}\n", "mix/a.go": "package a\n", "mix/b.go": "package b\n"},
			cwd:      "mix",
			golangci: 1, want: 1, stderr: "",
			stdout: "mix/a.go:1: : found packages a (a.go) and b (b.go) in (typecheck)\npackage a\n1 issues:\n* typecheck: 1\n",
		},
		{
			name:     "an import cycle, run from its directory",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "t/a.go": "package t\n\nimport \"example.com/m/t\"\n"},
			cwd:      "t",
			golangci: 1, want: 1, stderr: "",
			stdout: "t/a.go:1: : import cycle not allowed: import stack: [example.com/m/t example.com/m/t] (typecheck)\npackage t\n1 issues:\n* typecheck: 1\n",
		},
		{
			name:     "two package names across test files only",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "t/a_test.go": "package a\n", "t/b_test.go": "package b\n"},
			golangci: 1, want: 1, stderr: "",
			stdout: "t/a_test.go:1: : found packages a (a_test.go) and b (b_test.go) in t (typecheck)\npackage a\n1 issues:\n* typecheck: 1\n",
		},
		{
			name:     "a load error in a package with no Go file left",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "ok/ok.go": "package ok\n", "t/a.go": "//go:build (\n\npackage t\n"},
			golangci: 7, want: 7, stdout: "0 issues.\n",
			stderr:    "typechecking error: a.go: parsing //go:build line: missing close paren\n",
			divergent: "stderr: golangci-lint prints the line as level=error msg=\"[linters_context] typechecking error: ...\"",
		},
		{
			name:     "an unknown flag",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "a.go": "package a\n"},
			args:     []string{"-bogus-flag"},
			golangci: 3, want: 2, stdout: "",
			divergent: "vxlint's command line is its own: a usage error exits 2, as the flag package does",
		},
		{
			name:     "a path that does not exist",
			files:    map[string]string{"go.mod": mod, ".golangci.yml": govetOnly, "a.go": "package a\n"},
			args:     []string{"./missing/..."},
			golangci: 7, want: 2, stdout: "", stderr: "stat ./missing: no such file or directory\n",
			divergent: "a usage error: golangci-lint logs it as a typechecking error and prints 0 issues.",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if c.divergent == "" && c.want != c.golangci {
				t.Fatalf("want %d, golangci-lint 2.15.0 exits %d: a difference needs a note", c.want, c.golangci)
			}
			dir := t.TempDir()
			vxlinttest.Write(t, dir, c.files)
			t.Chdir(filepath.Join(dir, c.cwd))
			args := c.args
			if args == nil {
				args = []string{"./..."}
			}
			var out, errOut strings.Builder
			code := app.Tool{Host: typedhost.Host{}}.Main("vxlint", append([]string{"-delegate=false", "-no-cache"}, args...), &out, &errOut)
			if code != c.want {
				t.Errorf("exit %d, want %d (golangci-lint 2.15.0: %d)", code, c.want, c.golangci)
			}
			if out.String() != c.stdout {
				t.Errorf("stdout:\n%q\nwant:\n%q", out.String(), c.stdout)
			}
			if c.stderr != "" || c.divergent == "" {
				if errOut.String() != c.stderr {
					t.Errorf("stderr:\n%q\nwant:\n%q", errOut.String(), c.stderr)
				}
			} else if !strings.Contains(errOut.String(), "flag provided but not defined: -bogus-flag") {
				t.Errorf("stderr lacks the flag error:\n%s", errOut.String())
			}
		})
	}
}
