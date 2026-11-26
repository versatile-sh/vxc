package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
	"github.com/versatile-sh/vxc/lint/app/typedhost"
)

func TestGosecSameLineOrderIsStable(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":        "module example.com/m\n\ngo 1.24\n",
		".golangci.yml": "version: \"2\"\nlinters:\n  default: none\n  enable: [gosec]\n",
		"a.go":          "package m\n\nimport (\n\t\"os\"\n\t\"path/filepath\"\n)\n\nfunc F() error {\n\treturn os.WriteFile(filepath.Join(os.TempDir(), \"x\"), []byte(\"a\"), 0644)\n}\n",
	}
	for name, body := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	run := func() string {
		var out, errOut bytes.Buffer
		app.Tool{Host: typedhost.Host{}}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-format", "text", dir}, &out, &errOut)
		return out.String()
	}
	first := run()
	if !strings.Contains(first, "G303") || strings.Contains(first, "G306") {
		t.Fatalf("uniq-by-line keeps G303 of the two gosec findings on the line, got %q", first)
	}
	for i := range 10 {
		if out := run(); out != first {
			t.Fatalf("run %d differs from run 0:\n%s\nvs\n%s", i+1, out, first)
		}
	}
}
