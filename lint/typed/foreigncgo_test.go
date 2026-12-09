package typed_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

func TestForeignTestDependencyKeepsItsCgoSources(t *testing.T) {
	needCCompiler(t)
	t.Setenv("CGO_ENABLED", "1")
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":                 "module example.com/m\n\ngo 1.25.0\n",
		"owner/owner.go":         "package owner\n\nconst Value = 1\n",
		"owner/owner_test.go":    "package owner\n\nconst TestOnly = 2\n",
		"owner/external_test.go": "package owner_test\n\nimport (\"testing\"; \"example.com/m/dep\")\n\nfunc TestValue(t *testing.T) { if dep.Value != 2 { t.Fatal(dep.Value) } }\n",
		"dep/dep.go": `package dep

// #define C_VALUE 1
import "C"
import (
	"os"
	"example.com/m/owner"
)

const Value = C.C_VALUE + owner.Value

func Check() { os.Chdir(".") }
`,
	} {
		writeFile(t, filepath.Join(dir, name), body)
	}
	loader := typed.KitLoad{Environ: os.Environ(), CacheDir: t.TempDir()}
	_, packages, err := loader.Load(t.Context(), dir, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(packages, func(p *typed.Package) bool {
		return p.Path() == "example.com/m/dep" && p.ForTest == "example.com/m/owner" && p.DepOnly
	}) {
		t.Fatal("fixture did not create a cgo dependency in another package's test variant")
	}
	analyzers, err := full.Select([]string{"errcheck", "govet"})
	if err != nil {
		t.Fatal(err)
	}
	store := cache.NewMemory()
	for i := range 2 {
		res, err := typed.Run(t.Context(), typed.Options{
			Dir: dir, Patterns: []string{"./..."}, Analyzers: analyzers, Loader: loader, Store: store, Workers: 2, Version: "foreign-cgo-test", Levers: typed.AllLevers(),
		})
		if err != nil || len(res.Errors) > 0 || len(res.Broken) > 0 || res.Uncompiled {
			t.Fatalf("run %d: err=%v errors=%v broken=%v uncompiled=%t", i, err, res.Errors, res.Broken, res.Uncompiled)
		}
		if len(res.Findings) != 1 || res.Findings[0].Rule != "errcheck" || !strings.HasSuffix(res.Findings[0].Pos.Filename, "dep.go") {
			t.Fatalf("run %d: want original errcheck finding, got %+v", i, res.Findings)
		}
	}
}
