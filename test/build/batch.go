package build

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Batch is what the native builds of one module share: go env's values and go list's view of their dependencies.
type Batch struct {
	env   map[string]string
	deps  map[string]listed
	tests func() (map[string]listed, error)
}

// Resolve runs go env, go list -export -deps over the union of the roots and go list -test once for pkgs, from dir;
// it returns once the dependencies are listed; the -test answer, with go's own test archives, is awaited when used.
func Resolve(ctx context.Context, dir string, env []string, in Instrument, pkgs []Package) (*Batch, error) {
	return ResolveWith(ctx, dir, env, nil, in, pkgs)
}

// ToolEnvKeys is the go env keys a native build reads; a caller that already holds their values passes them to ResolveWith.
func ToolEnvKeys() []string { return slices.Clone(toolEnv) }

// ResolveWith is Resolve using known, go env's values for every key of ToolEnvKeys, instead of running go env.
func ResolveWith(ctx context.Context, dir string, env []string, known map[string]string, in Instrument, pkgs []Package) (*Batch, error) {
	vals := known
	if !slices.ContainsFunc(toolEnv, func(k string) bool { _, ok := known[k]; return !ok }) {
		vals = maps.Clone(known)
	} else {
		var err error
		if vals, err = goEnv(ctx, dir, env, toolEnv...); err != nil {
			return nil, err
		}
	}
	b := &Batch{env: vals, deps: map[string]listed{}, tests: func() (map[string]listed, error) { return nil, nil }}
	var roots, tested []string
	for _, p := range pkgs {
		r, err := rootsOf(p, in)
		if err != nil {
			continue
		}
		roots, tested = append(roots, r...), append(tested, p.ImportPath)
	}
	if len(tested) == 0 {
		return b, nil
	}
	flags, err := in.listFlags(vals["GOOS"], vals["GOARCH"], dir)
	if err != nil {
		return nil, err
	}
	testArgs := []string{"-test", in.tagFlag()}
	if in.Cover == nil && !in.Fuzz {
		testArgs = slices.Concat([]string{"-test", "-export"}, flags)
	}
	b.tests = sync.OnceValues(func() (map[string]listed, error) {
		all, err := list(ctx, dir, env, slices.Concat(testArgs, tested))
		if err != nil {
			return nil, err
		}
		out := map[string]listed{}
		for _, l := range all {
			out[l.ImportPath] = l
		}
		return out, nil
	})
	go func() { _, _ = b.tests() }()
	deps, err := list(ctx, dir, env, slices.Concat([]string{"-export", "-deps"}, flags, slices.Compact(sorted(roots))))
	if err != nil {
		return nil, err
	}
	for _, d := range deps {
		b.deps[d.ImportPath] = d
	}
	return b, nil
}

func rootsOf(p Package, in Instrument) ([]string, error) {
	fset := token.NewFileSet()
	var roots []string
	name := ""
	for i, n := range slices.Concat(p.CgoFiles, p.GoFiles, p.TestGoFiles, p.XTestGoFiles) {
		f, err := parser.ParseFile(fset, filepath.Join(p.Dir, n), nil, parser.ImportsOnly|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if i == len(p.CgoFiles) {
			name = f.Name.Name
		}
		read := imports
		if i < len(p.CgoFiles) {
			read = cgoImports
		}
		paths, err := read([]*ast.File{f})
		if err != nil {
			return nil, err
		}
		roots = append(roots, paths...)
	}
	return testRoots(p.ImportPath, roots, in, ownArchive(p, in, name)), nil
}

func ownArchive(p Package, in Instrument, name string) bool {
	return len(p.TestGoFiles) == 0 && len(p.GoFiles) > 0 && name != "main" && in.Cover == nil && !in.Fuzz
}

func testRoots(pkg string, imported []string, in Instrument, own bool) []string {
	roots := slices.Concat(imported, []string{"os", "reflect", "testing", "testing/internal/testdeps"}, in.roots())
	if own {
		return slices.Compact(sorted(append(roots, pkg)))
	}
	return slices.DeleteFunc(slices.Compact(sorted(roots)), func(s string) bool { return s == pkg })
}

func (b *Batch) importcfg(pkg string, roots []string) (importcfg, error) {
	cfg := importcfg{}
	seen := map[string]bool{}
	own := slices.Contains(roots, pkg)
	for _, r := range roots {
		d, ok := b.deps[r]
		if !ok {
			return nil, fmt.Errorf("%w: dependency %s was not listed", ErrUnsupported, r)
		}
		for _, name := range append([]string{r}, d.Deps...) {
			if seen[name] {
				continue
			}
			seen[name] = true
			if err := b.add(cfg, pkg, name, own); err != nil {
				return nil, err
			}
		}
	}
	return cfg, nil
}

func (b *Batch) add(cfg importcfg, pkg, name string, own bool) error {
	d, ok := b.deps[name]
	switch {
	case name == "unsafe":
		return nil
	case !ok || d.Error != nil || d.Export == "":
		return fmt.Errorf("%w: dependency %s did not build", ErrUnsupported, name)
	case !own && slices.Contains(d.Deps, pkg):
		return fmt.Errorf("%w: dependency %s imports the package under test", ErrUnsupported, name)
	case strings.Contains(name, "/vendor/"):
		return fmt.Errorf("%w: vendored dependency %s", ErrUnsupported, name)
	}
	cfg[name] = d.Export
	return nil
}

func (b *Batch) godebug(pkg string) (string, error) {
	all, err := b.tests()
	return all[pkg+".test"].DefaultGODEBUG, err
}

func (b *Batch) prebuilt(pkg string, variant, xtest bool, in Instrument) (importcfg, bool) {
	if in.Cover != nil || in.Fuzz {
		return nil, false
	}
	all, err := b.tests()
	if err != nil {
		return nil, false
	}
	get := func(name string) (string, bool) {
		l, ok := all[name]
		return l.Export, ok && l.Error == nil && l.Export != ""
	}
	out := importcfg{}
	for _, w := range []struct {
		want     bool
		key, pkg string
	}{{variant, pkg + " [" + pkg + ".test]", pkg}, {xtest, pkg + "_test [" + pkg + ".test]", pkg + "_test"}} {
		if !w.want {
			continue
		}
		a, ok := get(w.key)
		if !ok {
			return nil, false
		}
		out[w.pkg] = a
	}
	_, ok := get(pkg + ".test")
	return out, ok
}
