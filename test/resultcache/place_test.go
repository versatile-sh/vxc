package resultcache_test

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/resultcache"
)

func TestTellsPlaceFollowsTheLinkedCode(t *testing.T) {
	dir := t.TempDir()
	pkg := func(name, body string, imports []string, deps ...*load.Package) *load.Package {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name+".go"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return &load.Package{ImportPath: "m/" + name, Dir: dir, GoFiles: []string{name + ".go"}, Imports: imports, Imported: deps}
	}
	std := &load.Package{ImportPath: "runtime", Standard: true, Imports: []string{"runtime/debug"}}
	plain := pkg("plain", "package plain\n\nimport \"runtime\"\n\n// CallStack is no question for a place.\nvar n = runtime.NumCPU()\n", []string{"runtime"}, std)
	caller := pkg("caller", "package caller\n\nimport rt \"runtime\"\n\nvar _, f, _, _ = rt.Caller(0)\n", []string{"runtime"}, std)
	word := pkg("word", "package word\n\n// Caller is only a word here.\n", []string{"fmt"})
	above := pkg("above", "package above\n", []string{"m/caller"}, caller)
	long := pkg("long", "package long\n\nimport \"log\"\n\nfunc init() { log.SetFlags(log.Llongfile) }\n", []string{"log"})
	profile := pkg("profile", "package profile\n", []string{"runtime/pprof"})
	gone := &load.Package{ImportPath: "m/gone", Dir: dir, GoFiles: []string{"gone.go"}, Imports: []string{"log"}}
	var mains []*load.Package
	for _, p := range []*load.Package{plain, caller, word, above, long, profile, gone} {
		mains = append(mains, &load.Package{ImportPath: p.ImportPath + ".test", Imported: []*load.Package{std, p}})
	}
	got := slices.Sorted(maps.Keys(resultcache.TellsPlace(mains)))
	if want := []string{"m/above", "m/caller", "m/gone", "m/long", "m/profile"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestTellsPlaceEndsOnAnImportCycle(t *testing.T) {
	a, b := &load.Package{ImportPath: "m/a"}, &load.Package{ImportPath: "m/b"}
	a.Imported, b.Imported = []*load.Package{b}, []*load.Package{a}
	main := &load.Package{ImportPath: "m/a.test", Imported: []*load.Package{a}}
	if got := resultcache.TellsPlace([]*load.Package{main}); !got["m/a"] {
		t.Errorf("got %v: a package in an import cycle counts as one that can tell its place", got)
	}
}
