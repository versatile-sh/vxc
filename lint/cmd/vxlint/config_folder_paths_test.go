package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func TestFindingPathsAreRelativeToTheConfigFolder(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		"o.go":          "package m\n\nvar a = 1\nvar b = 2\n",
		"p.go":          "package m\n\nimport \"fmt\"\n\nfunc G() { fmt.Println(\"x\") }\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable:\n    - grouper\n    - forbidigo\n  settings:\n    grouper:\n      var-require-single-var: true\n    forbidigo:\n      forbid:\n        - pattern: ^fmt\\.Print.*$\noutput:\n  formats:\n    tab:\n      path: stdout\n",
		"sub/keep.txt":  "",
	}
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Chdir(filepath.Join(root, "sub"))
	var out, errOut bytes.Buffer
	app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-config", "../.golangci.yml", "-no-cache", "../..."}, &out, &errOut)
	want := "p.go:5:12  forbidigo  use of `fmt.Println` forbidden by pattern `^fmt\\.Print.*$`\n" +
		"o.go:4:1   grouper    should only use a single global 'var' declaration, 2 found\n" +
		"2 issues:\n* forbidigo: 1\n* grouper: 1\n"
	if out.String() != want {
		t.Fatalf("stdout:\n%q\nwant:\n%q", out.String(), want)
	}
}
