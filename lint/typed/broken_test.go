package typed_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func brokenRun(t *testing.T, files map[string]string) typed.Result {
	t.Helper()
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	for name, src := range files {
		writeFile(t, filepath.Join(dir, name), src)
	}
	as, err := full.Select([]string{"ineffassign"})
	if err != nil {
		t.Fatal(err)
	}
	res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: typed.GoList{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestARunNamesThePackagesThatFailToTypeCheck(t *testing.T) {
	res := brokenRun(t, map[string]string{
		"c/c.go": "package c\n\nvar V int = \"s\"\n",
		"a/a.go": "package a\n\nimport \"example.com/m/c\"\n\nfunc F() int { return c.V }\n",
	})
	if !slices.Equal(res.Broken, []string{"example.com/m/c"}) {
		t.Errorf("Broken = %v, want the ill-typed package only", res.Broken)
	}
}

func TestARunNamesTheCgoPackageItCannotPreprocess(t *testing.T) {
	res := brokenRun(t, map[string]string{
		"cg/cg.go": "package cg\n\n// #include \"vxc_missing_header.h\"\nimport \"C\"\n\nconst Level = 1\n",
		"a/a.go":   "package a\n\nfunc F() int { return 1 }\n",
	})
	if len(res.Errors) == 0 || !slices.Equal(res.Broken, []string{"example.com/m/cg"}) {
		t.Errorf("Errors = %v, Broken = %v, want the cgo package named", res.Errors, res.Broken)
	}
}
