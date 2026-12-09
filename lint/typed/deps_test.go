package typed_test

import (
	"context"
	"slices"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

type depRun struct {
	version  string
	settings string
	loader   typed.Loader
	names    []string
}

func lintWithDeps(t *testing.T, dir string, deps cache.Store, r depRun) (typed.Result, []string) {
	t.Helper()
	names := r.names
	if len(names) == 0 {
		names = []string{"staticcheck"}
	}
	as, err := full.Select(names)
	if err != nil {
		t.Fatal(err)
	}
	loader := r.loader
	if loader == nil {
		loader = typed.GoList{}
	}
	opts := typed.Options{Dir: dir, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Workers: 2, Version: r.version, Settings: r.settings, Levers: typed.AllLevers()}
	if deps != nil {
		opts.Store, opts.DepStore = cache.NewMemory(), deps
	}
	res, err := typed.Run(t.Context(), opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors) > 0 {
		t.Fatalf("errors: %v", res.Errors)
	}
	var out []string
	for _, f := range res.Findings {
		out = append(out, f.Pos.String()+": "+f.Rule+": "+f.Message)
	}
	return res, out
}

func TestAWarmDependencyStoreGivesTheFindingsOfAColdRun(t *testing.T) {
	dir := fixture(t)
	deps := cache.NewMemory()
	_, cold := lintWithDeps(t, dir, nil, depRun{version: "v1"})
	fill, filled := lintWithDeps(t, dir, deps, depRun{version: "v1"})
	warm, reused := lintWithDeps(t, dir, deps, depRun{version: "v1"})
	if !slices.Equal(filled, cold) || !slices.Equal(reused, cold) {
		t.Fatalf("findings differ:\ncold %v\nfill %v\nwarm %v", cold, filled, reused)
	}
	if fill.Stats.Hits != 0 || warm.Stats.Hits == 0 || warm.Stats.Checked == 0 {
		t.Fatalf("fill %+v, warm %+v; want the warm run to reuse the dependencies and check the project", fill.Stats, warm.Stats)
	}
}

func TestADependencyStoreEntryNeverCrossesAToolchainOrAnalyzerChange(t *testing.T) {
	dir := fixture(t)
	deps := cache.NewMemory()
	lintWithDeps(t, dir, deps, depRun{version: "v1"})
	for _, c := range []struct {
		name string
		run  depRun
	}{
		{"go version", depRun{version: "v1", loader: envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GoVersion = "go1.99" }}}},
		{"GOROOT", depRun{version: "v1", loader: envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GOROOT += "x" }}}},
		{"GOEXPERIMENT", depRun{version: "v1", loader: envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.Experiment += "x" }}}},
		{"GOARCH", depRun{version: "v1", loader: envLoader{Loader: typed.GoList{}, edit: func(e *typed.Env) { e.GOARCH = otherArch(e.GOARCH) }}}},
		{"analyzer build", depRun{version: "v2"}},
		{"analyzer settings", depRun{version: "v1", settings: `{"x":{}}`}},
		{"analyzer set", depRun{version: "v1", names: []string{"SA1019"}}},
	} {
		res, _ := lintWithDeps(t, dir, deps, c.run)
		if res.Stats.Hits != 0 {
			t.Errorf("%s: %d dependency entries reused; want none", c.name, res.Stats.Hits)
		}
	}
}

type modLoader struct{ version string }

func (l modLoader) Load(ctx context.Context, dir string, patterns []string) (typed.Env, []*typed.Package, error) {
	env, pkgs, err := typed.GoList{}.Load(ctx, dir, patterns)
	env.ModCache = dir
	for _, p := range pkgs {
		if p.Path() == "example.com/m/r" {
			p.Module = &typed.Module{Path: "example.com/m/r", Version: l.version, Dir: p.Dir}
		}
	}
	return env, pkgs, err
}

func TestAModuleCacheEntryNeverCrossesAModuleVersion(t *testing.T) {
	dir := fixture(t)
	deps := cache.NewMemory()
	checked := func(version string) bool {
		res, _ := lintWithDeps(t, dir, deps, depRun{version: "v1", loader: modLoader{version: version}})
		return slices.Contains(res.Checked, "example.com/m/r")
	}
	if !checked("v1.0.0") {
		t.Fatal("the first run did not check example.com/m/r")
	}
	if checked("v1.0.0") {
		t.Fatal("the same module version rechecked example.com/m/r; want it from the dependency store")
	}
	if !checked("v1.0.1") {
		t.Fatal("a new module version reused the entry of the old one")
	}
}
