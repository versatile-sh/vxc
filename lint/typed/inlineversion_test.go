package typed_test

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestInlineRefusesAStdlibCallIntoAFileOlderThanTheStdlib(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.13\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n\nimport \"io/ioutil\"\n\nfunc Read() ([]byte, error) { return ioutil.ReadFile(\"x\") }\n")
	writeFile(t, filepath.Join(dir, "b.go"), "//go:build go1.22\n\npackage m\n\nimport \"io/ioutil\"\n\nfunc Tagged() ([]byte, error) { return ioutil.ReadFile(\"y\") }\n")
	var got []string
	for _, f := range lint(t, dir, nil, nil, "v1", "inline").findings {
		got = append(got, f[strings.Index(f, "cannot"):])
	}
	slices.Sort(got)
	want := []string{
		"cannot inline call to ioutil.ReadFile (declared using go1.27.0) into a file using go1.13",
		"cannot inline call to ioutil.ReadFile (declared using go1.27.0) into a file using go1.22",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want golangci-lint 2.15.0's refusals, the standard library at the Go that built it and each file at its own version: %q", got, want)
	}
}
