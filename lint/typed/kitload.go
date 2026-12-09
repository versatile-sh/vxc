package typed

import (
	"context"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

// KitLoad is the Loader that lists packages with kit/load instead of go list; it runs go env once, and falls back to
// go list for what kit/load does not support (GOPATH mode, the all, std and cmd patterns) and whenever a package fails.
type KitLoad struct {
	Tags     []string
	Environ  []string
	CacheDir string
	// BeforeStandardCgo, when set, runs before the standard-library cgo packages are preprocessed.
	BeforeStandardCgo func(ctx context.Context)
}

// Load lists the packages of patterns in dir.
func (k KitLoad) Load(ctx context.Context, dir string, patterns []string) (Env, []*Package, error) {
	env, err := k.Env(ctx, dir)
	if err != nil {
		return env, nil, err
	}
	pkgs, err := k.List(ctx, dir, patterns)
	return env, pkgs, err
}

// Env runs go env in dir, or reads its answer from the cache when nothing go env depends on changed.
func (k KitLoad) Env(ctx context.Context, dir string) (Env, error) {
	env, err := memoEnv(ctx, k.CacheDir, dir, k.Environ, k.goList().Env)
	env.Tags = k.Tags
	return env, err
}

// Compile runs the cgo preprocessor through go list, which kit/load does not replace.
func (k KitLoad) Compile(ctx context.Context, dir string, paths []string) (map[string][]string, error) {
	return k.goList().Compile(ctx, dir, paths)
}

// CompileWithoutTests runs Go's cgo preprocessor without compiling tests of the requested paths.
func (k KitLoad) CompileWithoutTests(ctx context.Context, dir string, paths []string) (map[string][]string, error) {
	return k.goList().CompileWithoutTests(ctx, dir, paths)
}

// ExportImports builds the archives of the imports of the cgo packages about to be preprocessed.
func (k KitLoad) ExportImports(ctx context.Context, dir string, paths []string) error {
	return k.goList().ExportImports(ctx, dir, paths)
}

// CompileStandard preprocesses standard-library cgo packages without asking Go for export data.
func (k KitLoad) CompileStandard(ctx context.Context, dir string, paths []string, tests bool) (map[string][]string, error) {
	if k.BeforeStandardCgo != nil {
		k.BeforeStandardCgo(ctx)
	}
	return k.goList().CompileStandard(ctx, dir, paths, tests)
}

func (k KitLoad) goList() GoList { return GoList{Tags: k.Tags, Environ: k.Environ} }

// List runs kit/load, or go list when kit/load cannot answer exactly; go version first parses GOFLAGS as the go command does.
func (k KitLoad) List(ctx context.Context, dir string, patterns []string) ([]*Package, error) {
	fallback := func() ([]*Package, error) { return k.goList().List(ctx, dir, patterns) }
	env, err := k.Env(ctx, dir)
	if err != nil {
		return nil, err
	}
	if env.GoFlags != "" {
		if _, err := goCmd(ctx, dir, k.Environ, "version"); err != nil {
			return nil, err
		}
	}
	if env.GoMod == "" || env.GoMod == "/dev/null" {
		return fallback()
	}
	cfg := load.FromGoEnv(map[string]string{
		"GOROOT": env.GOROOT, "GOMODCACHE": env.ModCache, "GOOS": env.GOOS, "GOARCH": env.GOARCH, "GOVERSION": env.GoVersion,
		"CGO_ENABLED": env.CgoEnabled, "GOWORK": env.GoWork, "GOFLAGS": env.GoFlags,
	}, dir)
	cfg.Tests, cfg.CacheDir = true, k.CacheDir
	if len(k.Tags) > 0 {
		cfg.Tags = k.Tags
	}
	if cfg.Mod == "mod" && cfg.GOWORK != "off" {
		return fallback()
	}
	res, err := load.Load(cfg, patterns...)
	if err != nil {
		return fallback()
	}
	out := make([]*Package, 0, len(res.Packages))
	for _, p := range res.Packages {
		if p.Err != nil {
			return fallback()
		}
		out = append(out, convert(p))
	}
	return out, nil
}

func convert(p *load.Package) *Package {
	q := &Package{ID: p.ImportPath, Name: p.Name, Dir: p.Dir, GoFiles: p.GoFiles, CgoFiles: p.CgoFiles, SFiles: p.SFiles, SysoFiles: p.SysoFiles,
		TestGoFiles: p.TestGoFiles, XTestGoFiles: p.XTestGoFiles, Imports: p.Imports,
		ForTest: p.ForTest, DepOnly: p.DepOnly, Standard: p.Standard, Module: module(p.Module)}
	for _, id := range p.Imports {
		path, _, _ := strings.Cut(id, " ")
		for _, v := range []string{"vendor/", "cmd/vendor/"} {
			path = strings.TrimPrefix(path, v)
		}
		if path != id {
			if q.ImportMap == nil {
				q.ImportMap = map[string]string{}
			}
			q.ImportMap[path] = id
		}
	}
	return q
}

func module(m *load.Module) *Module {
	if m == nil {
		return nil
	}
	return &Module{Path: m.Path, Version: m.Version, Dir: m.Dir, GoVersion: m.GoVersion, Main: m.Main, Replace: module(m.Replace)}
}
