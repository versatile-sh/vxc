package format_test

import (
	"bytes"
	"context"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
)

func TestImportsCleanIsSoundAgainstGoimports(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n\ngo 1.22\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	proj, err := gomod.Load(gomod.Env{GOROOT: build.Default.GOROOT, GOOS: build.Default.GOOS, GOARCH: build.Default.GOARCH}, dir)
	if err != nil {
		t.Fatal(err)
	}
	src := &gomod.Source{Project: proj, Index: &gomod.Index{}}
	exact := &format.Pipeline{GoImports: &format.GoImports{LocalPrefix: "net"}, Project: proj, Source: src, Exact: true}
	var c format.Checker
	proved, files := 0, 0
	for _, pkg := range []string{"net", "go", "encoding", "text", "fmt", "os", "io", "strings", "bytes", "sort", "flag", "log", "time"} {
		root := filepath.Join(build.Default.GOROOT, "src", pkg)
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.Contains(path, "testdata") {
				return nil
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			files++
			if !c.ImportsClean(data, false, "net", false) {
				return nil
			}
			proved++
			res, err := exact.File(context.Background(), path, data, false, false)
			if err != nil || !bytes.Equal(res.Out, data) {
				t.Errorf("%s: ImportsClean is true but goimports changes the file (err %v)", path, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Logf("proved %d of %d files", proved, files)
	if proved == 0 {
		t.Fatal("no file was proved")
	}
}

func TestImportsCleanCases(t *testing.T) {
	cases := []struct {
		name, src string
		want      bool
	}{
		{"used", "package p\n\nimport \"fmt\"\n\nvar _ = fmt.Sprint\n", true},
		{"unused", "package p\n\nimport \"fmt\"\n\nvar _ = 1\n", false},
		{"missing", "package p\n\nvar _ = fmt.Sprint\n", false},
		{"declared in the file", "package p\n\nvar cfg struct{ Name string }\n\nvar _ = cfg.Name\n", true},
		{"declared elsewhere in the package", "package p\n\nvar _ = cfg.Name\n", false},
		{"local shadows the import", "package p\n\nimport \"fmt\"\n\nfunc f() { fmt := struct{ X int }{}; _ = fmt.X }\n", false},
		{"unexported selector", "package p\n\nimport \"fmt\"\n\nvar _ = fmt.x\n", false},
		{"alias", "package p\n\nimport f \"fmt\"\n\nvar _ = f.Sprint\n", true},
		{"blank import", "package p\n\nimport _ \"embed\"\n\nvar _ = 1\n", true},
		{"embed directive", "package p\n\nimport _ \"embed\"\n\n//go:embed a.txt\nvar s string\n", false},
		{"embed directive without import", "package p\n\n//go:embed a.txt\nvar s string\n", false},
		{"groups unsorted", "package p\n\nimport (\n\t\"os\"\n\t\"fmt\"\n)\n\nvar _, _ = fmt.Sprint, os.Args\n", false},
		{"std and third party in one run", "package p\n\nimport (\n\t\"fmt\"\n\t\"example.com/x\"\n)\n\nvar _, _ = fmt.Sprint, x.Y\n", false},
		{"two groups", "package p\n\nimport (\n\t\"fmt\"\n\n\t\"example.com/x\"\n)\n\nvar _, _ = fmt.Sprint, x.Y\n", true},
		{"comment in the block", "package p\n\nimport (\n\t// c\n\t\"fmt\"\n)\n\nvar _ = fmt.Sprint\n", false},
		{"two declarations", "package p\n\nimport \"fmt\"\nimport \"os\"\n\nvar _, _ = fmt.Sprint, os.Args\n", false},
	}
	var c format.Checker
	for _, tc := range cases {
		if got := c.ImportsClean([]byte(tc.src), false, "example.com", false); got != tc.want {
			t.Errorf("%s: got %v, want %v", tc.name, got, tc.want)
		}
	}
}
