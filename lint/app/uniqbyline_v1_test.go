package app_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/app"
)

func TestV1OutputUniqByLineIsRead(t *testing.T) {
	const src = "package uq\n\nfunc init() {}; func init() {}\n\nfunc init() {}\n"
	count := func(config string) int {
		t.Helper()
		root := t.TempDir()
		for name, body := range map[string]string{
			"go.mod":        "module m\n\ngo 1.22\n",
			"a.go":          src,
			".golangci.yml": config,
		} {
			if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		cwd, _ := os.Getwd()
		if err := os.Chdir(root); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = os.Chdir(cwd) }()
		var out, errOut bytes.Buffer
		exit := app.Tool{}.Main("vxlint", []string{"-delegate=false", "-no-cache", "-format", "json", "."}, &out, &errOut)
		if exit == 2 || exit == 3 {
			t.Fatalf("exit %d: %s", exit, errOut.String())
		}
		var found []map[string]any
		if err := json.Unmarshal(out.Bytes(), &found); err != nil {
			t.Fatalf("%v\n%s", err, out.String())
		}
		return len(found)
	}
	const base = "linters:\n  disable-all: true\n  enable: [gochecknoinits]\n"
	if got := count(base); got != 2 {
		t.Fatalf("default uniq-by-line: %d findings, want 2 (one per line, as golangci-lint 1.64.8)", got)
	}
	if got := count(base + "output:\n  uniq-by-line: false\n"); got != 3 {
		t.Fatalf("output.uniq-by-line false: %d findings, want 3 (every finding, as golangci-lint 1.64.8)", got)
	}
}
