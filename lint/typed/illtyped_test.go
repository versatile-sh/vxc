package typed_test

import (
	"os"
	"os/exec"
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

func TestACgoDependencyConstantKeepsItsTypeForTheCallerThatPassesIt(t *testing.T) {
	needCCompiler(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "dep/go.mod"), "module example.com/dep\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "dep/dep.go"), "package dep\n\n/*\n#define ONE 1\n*/\nimport \"C\"\n\ntype Flag uint32\n\nconst One = Flag(C.ONE)\n")
	writeFile(t, filepath.Join(dir, "m/go.mod"), "module example.com/m\n\ngo 1.22\n\nrequire example.com/dep v0.0.0\n\nreplace example.com/dep => ../dep\n")
	writeFile(t, filepath.Join(dir, "m/a.go"), "package m\n\nimport \"example.com/dep\"\n\nfunc use(dep.Flag) {}\n\nfunc F() { use(dep.One) }\n")
	got := lint(t, filepath.Join(dir, "m"), cache.NewMemory(), nil, "v1", "govet")
	for _, f := range got.findings {
		if strings.Contains(f, "typecheck") {
			t.Errorf("false typecheck finding: %s", f)
		}
	}
}

func TestACgoDependencyThatCannotBePreprocessedDoesNotCostAnotherItsConstantTypes(t *testing.T) {
	needCCompiler(t)
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "dep/go.mod"), "module example.com/dep\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "dep/dep.go"), "package dep\n\n/*\n#define ONE 1\n*/\nimport \"C\"\n\ntype Flag uint32\n\nconst One = Flag(C.ONE)\n")
	writeFile(t, filepath.Join(dir, "bad/go.mod"), "module example.com/bad\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "bad/bad.go"), "package bad\n\n/*\n#include <nonexistent_hdr.h>\n*/\nimport \"C\"\n\nfunc Bad() { C.nothing() }\n")
	writeFile(t, filepath.Join(dir, "m/go.mod"), "module example.com/m\n\ngo 1.22\n\nrequire (\n\texample.com/dep v0.0.0\n\texample.com/bad v0.0.0\n)\n\nreplace example.com/dep => ../dep\n\nreplace example.com/bad => ../bad\n")
	writeFile(t, filepath.Join(dir, "m/a.go"), "package m\n\nimport (\n\t\"example.com/bad\"\n\t\"example.com/dep\"\n)\n\nfunc use(dep.Flag) {}\n\nfunc F() { use(dep.One); bad.Bad() }\n")
	got := lint(t, filepath.Join(dir, "m"), cache.NewMemory(), nil, "v1", "govet")
	for _, f := range got.findings {
		if strings.Contains(f, "dep.One") {
			t.Errorf("false typecheck finding: %s", f)
		}
	}
}

func needCCompiler(t *testing.T) {
	t.Helper()
	if _, err := exec.LookPath("gcc"); err != nil {
		if _, err := exec.LookPath("cc"); err != nil {
			if os.Getenv("VXC_SKIP_CGO_TESTS") != "" {
				t.Skip("no C compiler")
			}
			t.Fatal("no C compiler: install gcc, or set VXC_SKIP_CGO_TESTS=1")
		}
	}
}
