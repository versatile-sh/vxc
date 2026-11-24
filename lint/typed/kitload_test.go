package typed_test

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/lint/typed"
)

func describe(p *typed.Package) string {
	m := ""
	if p.Module != nil {
		m = p.Module.Path + "@" + p.Module.Version
	}
	keys := slices.Sorted(maps.Keys(p.ImportMap))
	var im []string
	for _, k := range keys {
		im = append(im, k+"="+p.ImportMap[k])
	}
	return fmt.Sprint(p.Name, p.Dir, p.GoFiles, p.CgoFiles, p.Imports, im, p.ForTest, p.DepOnly, p.Standard, m, p.Error != nil)
}

func listings(t *testing.T, dir string, l typed.Loader) map[string]string {
	t.Helper()
	_, pkgs, err := l.Load(t.Context(), dir, []string{"./..."})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, p := range pkgs {
		out[p.ID] = describe(p)
	}
	return out
}

func TestKitLoadListsWhatGoListLists(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "p/p_test.go"), "package p\n\nimport \"testing\"\n\nfunc TestP(t *testing.T) { Use() }\n")
	writeFile(t, filepath.Join(dir, "p/x_test.go"), "package p_test\n\nimport (\n\t\"net/http\"\n\t\"testing\"\n\n\t\"example.com/m/p\"\n)\n\nfunc TestX(t *testing.T) { p.Use(); _ = http.StatusOK }\n")
	compareLoaders(t, dir)
}

func compareLoaders(t *testing.T, dir string) {
	t.Helper()
	want := listings(t, dir, typed.GoList{})
	got := listings(t, dir, typed.KitLoad{Environ: os.Environ(), CacheDir: t.TempDir()})
	for id, w := range want {
		if filepath.Ext(id) == ".test" {
			continue
		}
		if g, ok := got[id]; !ok {
			t.Errorf("kit/load misses %s", id)
		} else if g != w {
			t.Errorf("%s:\n go list  %s\n kit/load %s", id, w, g)
		}
	}
	for id := range got {
		if _, ok := want[id]; !ok && filepath.Ext(id) != ".test" {
			t.Errorf("kit/load adds %s", id)
		}
	}
}

func TestKitLoadCompilesCgoPackages(t *testing.T) {
	dir := fixture(t)
	writeFile(t, filepath.Join(dir, "c/c.go"), "package c\n\n// int one(void) { return 1; }\nimport \"C\"\n\nfunc One() int { return int(C.one()) }\n")
	k := typed.KitLoad{Environ: append(os.Environ(), "CGO_ENABLED=1"), CacheDir: t.TempDir()}
	got, err := k.Compile(t.Context(), dir, []string{"example.com/m/c"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got["example.com/m/c"]) == 0 {
		t.Fatalf("no compiled files for the cgo package: %v", got)
	}
}
