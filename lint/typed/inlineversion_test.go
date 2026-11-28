package typed_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestInlineRefusesAStdlibCallIntoAFileOlderThanTheStdlib(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.13\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n\nimport \"io/ioutil\"\n\nfunc Read() ([]byte, error) { return ioutil.ReadFile(\"x\") }\n")
	got := lint(t, dir, nil, nil, "v1", "inline").findings
	if len(got) != 1 || !strings.Contains(got[0], "cannot inline call to ioutil.ReadFile (declared using go1.") || !strings.Contains(got[0], "into a file using go1.13") {
		t.Fatalf("findings = %q, want golangci-lint's refusal to inline into a go1.13 file", got)
	}
}
