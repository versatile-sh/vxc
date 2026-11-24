package typed

import "testing"

func TestACgoPackageDependsOnTheRuntimePackagesItsGeneratedCodeImports(t *testing.T) {
	pkgs := []*Package{
		{ID: "unsafe"},
		{ID: "syscall", Name: "syscall", Standard: true, DepOnly: true},
		{ID: "runtime/cgo", Name: "cgo", Standard: true, DepOnly: true},
		{ID: "m", Name: "m", CgoFiles: []string{"c.go"}, Imports: []string{"C"}},
		{ID: "n", Name: "n", Imports: []string{"syscall"}},
	}
	g, errs := newGraph(Env{}, pkgs, Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	have := func(from, to string) bool {
		for _, d := range g.byID[from].deps {
			if d.pkg.ID == to {
				return true
			}
		}
		return false
	}
	for _, to := range []string{"runtime/cgo", "syscall"} {
		if !have("m", to) {
			t.Errorf("cgo package m does not depend on %s", to)
		}
	}
	if have("n", "runtime/cgo") {
		t.Error("a pure Go package depends on runtime/cgo")
	}
	if len(g.byID["runtime/cgo"].dependents) != 1 || g.byID["m"].pending.Load() != 2 {
		t.Errorf("dependents=%d pending=%d", len(g.byID["runtime/cgo"].dependents), g.byID["m"].pending.Load())
	}
}
