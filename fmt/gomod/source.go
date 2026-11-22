package gomod

import (
	"context"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/fmt/internal/goimports"
)

// BuildContext is the build context goimports matches files with: the go/build defaults under the project's GOOS,
// GOARCH, cgo setting and GOROOT.
func (p *Project) BuildContext() *build.Context {
	ctx := build.Default
	if p.Env.GOROOT != "" {
		ctx.GOROOT = p.Env.GOROOT
	}
	if p.Env.GOOS != "" {
		ctx.GOOS = p.Env.GOOS
	}
	if p.Env.GOARCH != "" {
		ctx.GOARCH = p.Env.GOARCH
	}
	ctx.CgoEnabled = p.Env.CgoEnabled
	return &ctx
}

// Source answers goimports' questions about packages from the project and its index, never from the go command.
type Source struct {
	Project *Project
	Index   *Index
	once    sync.Once
	roots   []root
}

type root struct {
	dir    string
	prefix string
	cached bool
}

// LoadPackageNames returns the declared package name of each import path that resolves to a package directory.
func (s *Source) LoadPackageNames(_ context.Context, _ string, paths []string) (map[string]string, error) {
	names := map[string]string{}
	for _, path := range paths {
		dir, err := s.Project.FindPackage(path)
		if err != nil {
			continue
		}
		if name, err := goimports.PackageDirName(dir); err == nil {
			names[path] = name
		}
	}
	return names, nil
}

// ResolveReferences finds, for each missing package name, the package goimports would import to provide its symbols.
func (s *Source) ResolveReferences(ctx context.Context, filename string, refs goimports.References) ([]*goimports.Result, error) {
	abs, err := filepath.Abs(filename)
	if err != nil {
		return nil, err
	}
	srcDir := filepath.Dir(abs)
	filePkg := ""
	if f, err := parser.ParseFile(token.NewFileSet(), abs, nil, parser.PackageClauseOnly); err == nil {
		filePkg = f.Name.Name
	}
	s.once.Do(s.initRoots)
	var cands []goimports.Candidate
	for _, r := range s.roots {
		for _, pk := range s.Index.Packages(r.dir, r.prefix, r.cached) {
			cands = append(cands, goimports.Candidate{Dir: pk.Dir, ImportPath: pk.ImportPath, Cached: r.cached})
		}
	}
	nameOf := func(c goimports.Candidate) string { return s.Index.Name(c.Dir, c.Cached) }
	load := func(ctx context.Context, dir string, includeTest bool) (string, []string, error) {
		return s.Index.Exports(ctx, s.Project.BuildContext(), dir, includeTest, strings.HasPrefix(dir, s.Project.Env.GOMODCACHE))
	}
	var out []*goimports.Result
	for name, syms := range refs {
		c, err := goimports.Search(ctx, srcDir, filename, filePkg, cands, nameOf, name, syms, load)
		if err != nil {
			return nil, err
		}
		if c != nil {
			out = append(out, &goimports.Result{
				Import:  &goimports.ImportInfo{ImportPath: c.ImportPath},
				Package: &goimports.PackageInfo{Name: name, Exports: syms},
			})
		}
	}
	return out, nil
}

func (s *Source) initRoots() {
	p := s.Project
	if p.Env.GOROOT != "" {
		s.roots = append(s.roots, root{dir: filepath.Join(p.Env.GOROOT, "src"), cached: true})
	}
	for _, m := range p.Mains {
		s.roots = append(s.roots, root{dir: m.Dir, prefix: m.Path})
	}
	if p.Vendor != "" {
		s.roots = append(s.roots, root{dir: p.Vendor})
		return
	}
	for _, m := range p.Mods {
		s.roots = append(s.roots, root{dir: m.Dir, prefix: m.Path, cached: p.Env.GOMODCACHE != "" && strings.HasPrefix(m.Dir, p.Env.GOMODCACHE)})
	}
}

