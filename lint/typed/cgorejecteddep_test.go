package typed_test

import (
	"path/filepath"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestACgoPackageIsPreprocessedWhenOnlyTheCompilerRejectsADependency(t *testing.T) {
	needCCompiler(t)
	t.Setenv("CGO_ENABLED", "1")
	t.Setenv("GOCACHE", t.TempDir())
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.25.0\n")
	writeFile(t, filepath.Join(dir, "dep", "dep.go"), "package dep\n\nfunc N() int\n")
	writeFile(t, filepath.Join(dir, "root", "root.go"), "package root\n\n/*\n#include <stdlib.h>\n*/\nimport \"C\"\n\nimport (\n\t\"unsafe\"\n\n\t\"example.com/m/dep\"\n)\n\nfunc Free(p unsafe.Pointer) {\n\tC.free(p)\n\t_ = dep.N()\n}\n")
	writeFile(t, filepath.Join(dir, "root", "root_test.go"), "package root\n\nimport \"testing\"\n\nfunc TestFree(t *testing.T) { Free(nil) }\n")
	as, err := full.Select([]string{"govet"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{
		Dir: dir, Patterns: []string{"./root"}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "cgo-rejected-dep", Levers: typed.AllLevers(),
	})
	if err != nil || len(res.Errors) > 0 || len(res.Broken) > 0 || res.Uncompiled {
		t.Fatalf("err=%v errors=%v broken=%v uncompiled=%t", err, res.Errors, res.Broken, res.Uncompiled)
	}
	if res.Stats.Checked == 0 {
		t.Fatal("the cgo package was not checked")
	}
}
