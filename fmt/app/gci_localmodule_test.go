package app_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/app"
)

const localModuleConfig = "version: \"2\"\nformatters:\n  enable: [gci]\n  settings:\n    gci:\n      sections: [standard, default, localmodule]\n"

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestGolangciLocalModuleIsTheGoModModuleNotTheWorkspace(t *testing.T) {
	const src = "package root\n\nimport (\n\t\"example.com/b/x\"\n\t\"github.com/z/q\"\n\t\"example.com/root/y\"\n\t\"example.com/a/y\"\n\t\"fmt\"\n)\n"
	const want = "package root\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/a/y\"\n\t\"example.com/b/x\"\n\t\"github.com/z/q\"\n\n\t\"example.com/root/y\"\n)\n"
	tr := newTree(t, map[string]string{"r.go": src, "p/p.go": want, ".golangci.yml": localModuleConfig})
	writeFiles(t, tr.dir, map[string]string{
		"go.mod":   "module example.com/root\n\ngo 1.22\n",
		"go.work":  "go 1.22\n\nuse (\n\t.\n\t./a\n\t./b\n)\n",
		"a/go.mod": "module example.com/a\n\ngo 1.22\n",
		"b/go.mod": "module example.com/b\n\ngo 1.22\n",
	})
	if out, _, err := tr.run("", "r.go"); err != nil || out != want {
		t.Fatalf("golangci-lint fmt keeps the other workspace modules in default: %v\ngot:\n%s", err, out)
	}
	found, err := app.Check(tr.dir, filepath.Join(tr.dir, ".golangci.yml"), "gci", "strict")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		if strings.HasSuffix(f.Pos.Filename, "p.go") {
			t.Fatalf("golangci-lint run reports nothing on p/p.go: %v", found)
		}
	}
}

func TestGolangciLocalModuleComesFromTheGoModAboveTheWorkingDirectory(t *testing.T) {
	const src = "package pkg\n\nimport (\n\t\"example.com/m/y\"\n\t\"github.com/z/q\"\n\t\"fmt\"\n)\n"
	const want = "package pkg\n\nimport (\n\t\"fmt\"\n\n\t\"github.com/z/q\"\n\n\t\"example.com/m/y\"\n)\n"
	tr := newTree(t, map[string]string{"pkg/p.go": src, ".golangci.yml": localModuleConfig})
	t.Chdir(filepath.Join(tr.dir, "pkg"))
	if out, _, err := tr.run("", "p.go"); err != nil || out != want {
		t.Fatalf("golangci-lint fmt finds the module above the working directory: %v\ngot:\n%s", err, out)
	}
}

func TestGolangciLocalModuleWithoutAGoModFails(t *testing.T) {
	tr := newTree(t, map[string]string{"a/a.go": "package a\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n", ".golangci.yml": localModuleConfig})
	writeFiles(t, tr.dir, map[string]string{"go.work": "go 1.22\n\nuse ./a\n", "a/go.mod": "module example.com/a\n\ngo 1.22\n"})
	if err := os.Remove(filepath.Join(tr.dir, "go.mod")); err != nil {
		t.Fatal(err)
	}
	if _, _, err := tr.run("", "a/a.go"); err == nil || !strings.Contains(err.Error(), "localmodule section needs a go.mod") {
		t.Fatalf("golangci-lint fmt fails without a go.mod above the working directory: %v", err)
	}
}
