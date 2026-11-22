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

// Source answers goimports' questions about packages from the project and its index, never from the go command. It
// remembers every package it resolved for its whole life, so it lives for one run or one request.
type Source struct {
	Project *Project
	Index   *Index
	once    sync.Once
	roots   []root
	cands   []goimports.Candidate
	dirs    sync.Map
	names   sync.Map
	exports sync.Map
	sibs    goimports.SiblingCache
}

// Siblings is the run's cache of sibling-file summaries, which goimports reads when a file alone does not resolve.
func (s *Source) Siblings() *goimports.SiblingCache { return &s.sibs }

type loaded struct {
	name string
	syms []string
	err  error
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
		if name := s.packageName(path); name != "" {
			names[path] = name
		}
	}
	return names, nil
}

func (s *Source) packageName(path string) string {
	if v, ok := s.names.Load(path); ok {
		name, _ := v.(string)
		return name
	}
	name := ""
	if dir, err := s.Project.FindPackage(path); err == nil {
		if n, err := goimports.PackageDirName(dir); err == nil {
			name = n
		}
	}
	s.names.Store(path, name)
	return name
}

func (s *Source) load(ctx context.Context, dir string, includeTest bool) (string, []string, error) {
	key := dir
	if includeTest {
		key += "\x00test"
	}
	if v, ok := s.exports.Load(key); ok {
		l, _ := v.(loaded)
		return l.name, l.syms, l.err
	}
	name, syms, err := s.Index.Exports(ctx, s.Project.BuildContext(), dir, includeTest, strings.HasPrefix(dir, s.Project.Env.GOMODCACHE))
	if ctx.Err() == nil {
		s.exports.Store(key, loaded{name, syms, err})
	}
	return name, syms, err
}

func (s *Source) nameOf(c goimports.Candidate) string {
	if v, ok := s.dirs.Load(c.Dir); ok {
		name, _ := v.(string)
		return name
	}
	name := s.Index.Name(c.Dir, c.Cached)
	s.dirs.Store(c.Dir, name)
	return name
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
	s.once.Do(s.init)
	var out []*goimports.Result
	for name, syms := range refs {
		c, err := goimports.Search(ctx, srcDir, filename, filePkg, s.cands, s.nameOf, name, syms, s.load)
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

func (s *Source) init() {
	s.initRoots()
	s.initCandidates()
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

func (s *Source) initCandidates() {
	for _, r := range s.roots {
		for _, pk := range s.Index.Packages(r.dir, r.prefix, r.cached) {
			s.cands = append(s.cands, goimports.Candidate{Dir: pk.Dir, ImportPath: pk.ImportPath, Cached: r.cached})
		}
	}
}
