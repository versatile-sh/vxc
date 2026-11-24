package typed

import "testing"

func TestACgoPackageWaitsForTheRuntimePackagesItsGeneratedCodeImports(t *testing.T) {
	pkgs := []*Package{
		{ID: "runtime/cgo", Name: "cgo", Standard: true, CgoFiles: []string{"cgo.go"}},
		{ID: "syscall", Name: "syscall", Standard: true},
		{ID: "fmt", Name: "fmt", Standard: true},
		{ID: "example.com/m", Name: "m", CgoFiles: []string{"c.go"}, Imports: []string{"fmt"}},
	}
	g, errs := newGraph(Env{}, pkgs, Options{})
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	deps := func(id string) map[string]bool {
		out := map[string]bool{}
		for _, d := range g.byID[id].deps {
			out[d.pkg.ID] = true
		}
		return out
	}
	if got := deps("example.com/m"); !got["fmt"] || !got["runtime/cgo"] || !got["syscall"] || len(got) != 3 {
		t.Errorf("deps of the cgo package = %v, want fmt, runtime/cgo and syscall", got)
	}
	if got := deps("runtime/cgo"); len(got) != 0 {
		t.Errorf("runtime/cgo must not depend on itself or syscall: %v", got)
	}
}
