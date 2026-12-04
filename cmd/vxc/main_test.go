package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	cases := []struct {
		name   string
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{"no command prints usage", nil, 2, "", "Usage:"},
		{"an unknown command prints usage", []string{"build"}, 2, "", `unknown command "build"`},
		{"version prints the module version", []string{"version"}, 0, "vxc ", ""},
		{"help prints usage", []string{"help"}, 0, "vxc lint", ""},
		{"lint -h reaches vxlint", []string{"lint", "-h"}, 0, "", "usage: vxlint"},
		{"fmt -h reaches vxfmt", []string{"fmt", "-h"}, -1, "", "vxfmt"},
		{"debug without diff prints its usage", []string{"debug"}, 2, "", "vxc debug diff"},
		{"debug diff of a directory without a bundle fails", []string{"debug", "diff", "testdata-none", "testdata-none"}, 2, "", "vxc debug:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := run(c.args, strings.NewReader(""), &out, &errOut)
			if c.code >= 0 && code != c.code {
				t.Fatalf("exit %d, want %d; stderr %q", code, c.code, errOut.String())
			}
			if !strings.Contains(out.String(), c.stdout) || !strings.Contains(errOut.String(), c.stderr) {
				t.Fatalf("stdout %q, stderr %q", out.String(), errOut.String())
			}
		})
	}
}

func TestLintRunsEveryFormatterVxfmtReproducesWithoutGolangciLint(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.22\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\nformatters:\n  enable: [gci, gofmt, gofumpt, goimports]\nissues:\n  max-same-issues: 0\n",
		"a.go":          "package m\n\nfunc f(a []int)  int { return len(a) }\n",
		"b.go":          "package m\n\nimport \"strings\"\nimport \"fmt\"\n\nvar _ = strings.ToLower\nvar _ = fmt.Sprint\n",
		"c.go":          "package m\n\nvar c = 1\n",
		"d.go":          "package m\n\nconst d = 0755\n",
		"e.go":          "package m\n\nimport (\n\t\"github.com/x/y\"\n\t\"fmt\"\n)\n\nvar _, _ = fmt.Sprint, y.Y\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var out, errOut bytes.Buffer
	code := run([]string{"lint", dir}, strings.NewReader(""), &out, &errOut)
	want := []string{"a.go:3:1: File is not properly formatted (gci)", "b.go:3:1: File is not properly formatted (gci)", "d.go:3:1: File is not properly formatted (gofumpt)", "e.go:4:1: File is not properly formatted (gci)"}
	for _, w := range want {
		if !strings.Contains(out.String(), w) {
			t.Fatalf("stdout %q lacks %q (stderr %q)", out.String(), w, errOut.String())
		}
	}
	if code != 1 || strings.Contains(out.String(), "c.go") || strings.Contains(errOut.String(), "golangci-lint is not installed") {
		t.Fatalf("code %d stdout %q stderr %q", code, out.String(), errOut.String())
	}
}

func TestWorkspaceUsesOnlyPublicModules(t *testing.T) {
	root := filepath.Join("..", "..")
	data, err := os.ReadFile(filepath.Join(root, "go.work"))
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	inUse := false
	for line := range strings.Lines(string(data)) {
		s := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(s, "use ("):
			inUse = true
		case inUse && s == ")":
			inUse = false
		case inUse && s != "":
			dirs = append(dirs, s)
		case strings.HasPrefix(s, "use "):
			dirs = append(dirs, strings.TrimSpace(strings.TrimPrefix(s, "use ")))
		}
	}
	if len(dirs) == 0 {
		t.Fatal("go.work lists no modules")
	}
	for _, d := range dirs {
		clean := filepath.Clean(d)
		if clean == "bench" {
			t.Fatalf("go.work includes %s, which pulls in private modules", d)
		}
		mod, err := os.ReadFile(filepath.Join(root, clean, "go.mod"))
		if err != nil {
			t.Fatal(err)
		}
		text := string(mod)
		for _, forbidden := range []string{"github.com/versatile-sh/bench-engine", "github.com/versatile-sh/vxc/bench"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s/go.mod requires private dependency %s", clean, forbidden)
			}
		}
	}
}
