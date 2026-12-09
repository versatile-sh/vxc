package typed_test

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/typed"
	"github.com/versatile-sh/vxc/lint/typed/full"
)

type depModLoader struct{}

func (depModLoader) Load(ctx context.Context, dir string, patterns []string) (typed.Env, []*typed.Package, error) {
	env, pkgs, err := typed.GoList{}.Load(ctx, dir, patterns)
	env.ModCache = dir
	for _, p := range pkgs {
		if p.Path() == "example.com/m/dep" {
			p.Module = &typed.Module{Path: "example.com/m/dep", Version: "v1.0.0", Dir: p.Dir, GoVersion: "1.22"}
		}
	}
	return env, pkgs, err
}

func lintRoot(t *testing.T, dir string, deps cache.Store) (typed.Result, []string) {
	t.Helper()
	as, err := full.Select([]string{"staticcheck"})
	if err != nil {
		t.Fatal(err)
	}
	opts := typed.Options{Dir: dir, Patterns: []string{"./a"}, Analyzers: as, Loader: depModLoader{}, Workers: 2, Version: "v1", Levers: typed.AllLevers()}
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

func TestADependencyBodySkippedOnceIsCheckedWhenALaterRunNamesIt(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	writeFile(t, filepath.Join(dir, "dep/dep.go"), "package dep\n\nfunc Pure(x int) int { return x + 1 }\n\nfunc Other() {}\n\nfunc Same[T any](x T) T { return x }\n\ntype Box[T any] struct{ v T }\n\nfunc (b *Box[T]) Get() T { return b.v }\n")
	root := filepath.Join(dir, "a/a.go")
	writeFile(t, root, "package a\n\nimport \"example.com/m/dep\"\n\nfunc F() { dep.Other() }\n")
	deps := cache.NewMemory()
	if _, out := lintRoot(t, dir, deps); len(out) != 0 {
		t.Fatalf("first run findings %v, want none", out)
	}
	edit(t, root, "dep.Other()", "dep.Pure(1)")
	_, cold := lintRoot(t, dir, nil)
	if !slices.ContainsFunc(cold, func(s string) bool { return strings.Contains(s, "SA4017") }) {
		t.Fatalf("cold findings %v, want the SA4017 finding that needs dep.Pure's body", cold)
	}
	res, warm := lintRoot(t, dir, deps)
	if !slices.Equal(warm, cold) {
		t.Fatalf("findings after a skipped body:\nwarm %v\ncold %v", warm, cold)
	}
	if !slices.Contains(res.Checked, "example.com/m/dep") {
		t.Fatalf("checked %v; want example.com/m/dep rechecked with Pure's body", res.Checked)
	}
}

func TestAMutableDependencyBodySkippedOnceIsCheckedWhenALaterRunNamesIt(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/m\n\ngo 1.22\n")
	dep := filepath.Join(dir, "dep/dep.go")
	writeFile(t, dep, "package dep\n\nfunc Pure(x int) int { return x + 1 }\n\nfunc Other() {}\n")
	root := filepath.Join(dir, "a/a.go")
	writeFile(t, root, "package a\n\nimport \"example.com/m/dep\"\n\nfunc F() { dep.Other() }\n")
	run := func(store cache.Store) (typed.Result, []string) {
		t.Helper()
		as, err := full.Select([]string{"staticcheck"})
		if err != nil {
			t.Fatal(err)
		}
		res, err := typed.Run(t.Context(), typed.Options{Dir: dir, Patterns: []string{"./a"}, Analyzers: as, Loader: typed.GoList{}, Store: store, Workers: 2, Version: "v1", Levers: typed.AllLevers()})
		if err != nil || len(res.Errors) > 0 {
			t.Fatalf("run: %v %v", err, res.Errors)
		}
		var out []string
		for _, f := range res.Findings {
			out = append(out, f.Pos.String()+": "+f.Rule+": "+f.Message)
		}
		return res, out
	}
	store := cache.NewMemory()
	if _, out := run(store); len(out) != 0 {
		t.Fatalf("first run findings %v, want none", out)
	}
	edit(t, root, "dep.Other()", "dep.Pure(1)")
	_, cold := run(nil)
	if !slices.ContainsFunc(cold, func(s string) bool { return strings.Contains(s, "SA4017") }) {
		t.Fatalf("cold findings %v, want the SA4017 finding that needs dep.Pure's body", cold)
	}
	res, warm := run(store)
	if !slices.Equal(warm, cold) {
		t.Fatalf("findings after a skipped body:\nwarm %v\ncold %v", warm, cold)
	}
	if !slices.Contains(res.Checked, "example.com/m/dep") {
		t.Fatalf("checked %v; want example.com/m/dep rechecked with Pure's body", res.Checked)
	}
	edit(t, dep, "return x + 1", "return x + 2")
	res, _ = run(store)
	if !slices.Contains(res.Checked, "example.com/m/dep") {
		t.Fatalf("checked %v; want example.com/m/dep rechecked after its source changed", res.Checked)
	}
}
