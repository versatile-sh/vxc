package typed_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
)

const illTypedSrc = `package m

func G() int {
	x := 1
	x = 2
	return 0
}

func H() int {
	y := 1
	y = 2
	return y
}
`

func TestASyntacticAnalyzerStillReportsInAPackageThatDoesNotCompile(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "a.go"), illTypedSrc)
	got := lint(t, dir, cache.NewMemory(), nil, "v1", "ineffassign", "govet").findings
	joined := strings.Join(got, "\n")
	for _, want := range []string{"a.go:5: ineffassign", "a.go:10: ineffassign", "a.go:4: typecheck"} {
		if !strings.Contains(joined, want) {
			t.Errorf("findings lack %q:\n%s", want, joined)
		}
	}
}

func TestAModuleWithoutAGoDirectiveRejectsGenerics(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n")
	writeFile(t, filepath.Join(dir, "a.go"), "package m\n\nfunc F[T any](x T) T { return x }\n")
	joined := strings.Join(lint(t, dir, cache.NewMemory(), nil, "v1", "govet").findings, "\n")
	if !strings.Contains(joined, "requires go1.18 or later") {
		t.Errorf("findings:\n%s", joined)
	}
}

func TestACgoFindingKeepsThePathOfItsPackage(t *testing.T) {
	for range 2 {
		dir := t.TempDir()
		writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
		writeFile(t, filepath.Join(dir, "c.go"), "package m\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\n\n// Free is defin"+"ately a cgo file.\nfunc Free() { C.free(nil) }\n")
		writeFile(t, filepath.Join(dir, "a.go"), "package m\n")
		got := lint(t, dir, shared, nil, "v1", "misspell").findings
		if len(got) != 1 || !strings.HasPrefix(got[0], "c.go:8: misspell") {
			t.Fatalf("%s: findings %v", dir, got)
		}
	}
}
