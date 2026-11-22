package app

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/config"
	"github.com/versatile-sh/vxc/kit/nolint"
	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/rules"
	"github.com/versatile-sh/vxc/lint/typed"
)

type typedRequest struct {
	Root     string
	Names    []string
	Off      []string
	Loader   string
	CacheDir string
	NoCache  bool
	Tags     []string
	Workers  int
	Environ  []string
	Remote   string
	Stop     bool
	Settings map[string]map[string]any
}

type typedOutcome struct {
	Findings  []port.Finding
	Errors    []string
	CacheErr  string
	RemoteErr string
	Stats     typed.Stats
}

type tuning struct {
	levers    typed.Levers
	listCache bool
	budget    int64
}

var leverSwitches = map[string]func(*tuning){
	"signature-deps": func(t *tuning) { t.levers.SignatureOnlyDeps = false },
	"cutoff":         func(t *tuning) { t.levers.Cutoff = false },
	"prefilter":      func(t *tuning) { t.levers.Prefilter = false },
	"critical-path":  func(t *tuning) { t.levers.CriticalPath = false },
	"scoped-facts":   func(t *tuning) { t.levers.ScopedFacts = false },
	"shared-imports": func(t *tuning) { t.levers.SharedImports = false },
	"list-cache":     func(t *tuning) { t.listCache = false },
	"memory-budget":  func(t *tuning) { t.budget = 0 },
}

var loaders = map[string]func(r typedRequest, cacheDir string) typed.Lister{
	"kit": func(r typedRequest, cacheDir string) typed.Lister {
		return typed.KitLoad{Tags: r.Tags, Environ: r.Environ, CacheDir: cacheDir}
	},
	"go-list": func(r typedRequest, _ string) typed.Lister { return typed.GoList{Tags: r.Tags, Environ: r.Environ} },
}

func known[V any](m map[string]V) string { return strings.Join(slices.Sorted(maps.Keys(m)), ", ") }

func tune(off []string) (tuning, error) {
	t := tuning{levers: typed.AllLevers(), listCache: true, budget: typed.DefaultBudget}
	for _, name := range off {
		sw, ok := leverSwitches[name]
		if !ok {
			return t, fmt.Errorf("unknown lever %q; known levers: %s", name, known(leverSwitches))
		}
		sw(&t)
	}
	return t, nil
}

func runTyped(ctx context.Context, r typedRequest, state daemonState) (typedOutcome, error) {
	t, err := tune(r.Off)
	if err != nil {
		return typedOutcome{}, err
	}
	newLister, ok := loaders[r.Loader]
	if !ok {
		return typedOutcome{}, fmt.Errorf("unknown loader %q; known loaders: %s", r.Loader, known(loaders))
	}
	as, err := typed.Select(r.Names)
	if err == nil {
		as, err = typed.Configure(as, r.Settings)
	}
	if err != nil {
		return typedOutcome{}, err
	}
	salt, err := json.Marshal(r.Settings)
	if err != nil {
		return typedOutcome{}, err
	}
	var store, deps cache.Store
	var remote cache.Tolerant
	loadDir := ""
	if !r.NoCache {
		root, err := cacheRoot(r.CacheDir)
		if err != nil {
			return typedOutcome{}, err
		}
		if r.Remote != "" {
			rs, err := remoteStore(r.Remote, r.Environ)
			if err != nil {
				return typedOutcome{}, err
			}
			remote = cache.NewTolerant(rs)
		}
		tier := func(dir string) cache.Store {
			var s cache.Store = cache.Dir(filepath.Join(root, dir))
			if remote.Store != nil {
				s = cache.Layered{Fast: s, Slow: remote}
			}
			if state.mem != nil {
				s = cache.Layered{Fast: state.mem, Slow: s}
			}
			return s
		}
		store, deps, loadDir = tier(projectTier), tier(depsTier), filepath.Join(root, "load")
	}
	lister := newLister(r, loadDir)
	var loader typed.Loader = lister
	if store != nil && t.listCache {
		loader = typed.CachedList{List: lister, Store: store}
	}
	defer debug.SetGCPercent(debug.SetGCPercent(100))
	res, err := typed.Run(ctx, typed.Options{Dir: r.Root, Patterns: []string{"./..."}, Analyzers: as, Loader: loader, Store: store, DepStore: deps, Workers: r.Workers, Version: buildVersion(), Levers: t.levers, Budget: t.budget, Universe: state.universe, Settings: string(salt)})
	if err != nil {
		return typedOutcome{}, err
	}
	out := typedOutcome{Findings: res.Findings, Stats: res.Stats}
	for _, e := range res.Errors {
		out.Errors = append(out.Errors, e.Error())
	}
	if res.CacheErr != nil {
		out.CacheErr = res.CacheErr.Error()
	}
	if remote.Store != nil && remote.Err() != nil {
		out.RemoteErr = remote.Err().Error()
	}
	return out, nil
}

func typedAnalyzers(spec string, cfg *rules.Config) ([]typed.Analyzer, error) {
	names := splitList(spec)
	if spec == "" && cfg != nil {
		names = cfg.Typed
	}
	if len(names) == 0 || slices.Equal(names, []string{"none"}) {
		return nil, nil
	}
	as, err := typed.Select(names)
	if err != nil || cfg == nil {
		return as, err
	}
	return typed.Configure(as, cfg.TypedOpts)
}

func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return executableHash()
	}
	var b strings.Builder
	modified, revision := "", ""
	for _, s := range info.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			modified = s.Value
		}
	}
	if info.Main.Version == "(devel)" && (revision == "" || modified == "true") {
		return executableHash()
	}
	fmt.Fprint(&b, info.Main.Path, "@", info.Main.Version, "@", revision)
	for _, d := range info.Deps {
		fmt.Fprint(&b, ";", d.Path, "@", d.Version)
	}
	return b.String()
}

func executableHash() string {
	exe, err := os.Executable()
	if err != nil {
		return "unknown"
	}
	b, err := os.ReadFile(exe)
	if err != nil {
		return "unknown"
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func typedRunning(as []typed.Analyzer) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Name)
		if a.Linter != "" && !slices.Contains(out, a.Linter) {
			out = append(out, a.Linter)
		}
	}
	return out
}

func filterTyped(cfg *rules.Config, root string, found []port.Finding, running []string, ignoreNolint bool, errOut io.Writer) []port.Finding {
	byFile := map[string][]port.Finding{}
	var order []string
	for _, f := range found {
		if _, ok := byFile[f.Pos.Filename]; !ok {
			order = append(order, f.Pos.Filename)
		}
		byFile[f.Pos.Filename] = append(byFile[f.Pos.Filename], f)
	}
	cwd, _ := os.Getwd()
	var out []port.Finding
	for _, file := range order {
		list := byFile[file]
		if cfg != nil && cfg.Excluded(cfg.Rel(file)) {
			continue
		}
		rel := ""
		if cfg != nil {
			rel = cfg.Rel(file)
		}
		list = levelled(cfg, rel, list)
		if src, err := os.ReadFile(file); !ignoreNolint && err == nil && nolint.Relevant(src, func(rule string) bool { return slices.Contains(running, rule) }) {
			fset := token.NewFileSet()
			if af, err := parser.ParseFile(fset, file, src, parser.ParseComments|parser.SkipObjectResolution); err == nil {
				idx := nolint.Parse(fset, af)
				list = idx.Suppress(list)
				if cfg.Level(nolint.Unused, rel) != config.Off {
					active := func(rule string) bool { return slices.Contains(running, rule) && cfg.Level(rule, rel) != config.Off }
					list = append(list, levelled(cfg, rel, idx.Unused(active))...)
				}
			} else {
				fmt.Fprintln(errOut, err)
			}
		}
		for i := range list {
			list[i].Pos.Filename = display(root, cwd, list[i].Pos.Filename)
		}
		out = append(out, list...)
	}
	return out
}

func display(root, cwd, file string) string {
	if filepath.IsAbs(root) || cwd == "" {
		return file
	}
	if rel, err := filepath.Rel(cwd, file); err == nil && !strings.HasPrefix(rel, "..") {
		return rel
	}
	return file
}

func typedSettings(cfg *rules.Config) map[string]map[string]any {
	if cfg == nil {
		return nil
	}
	return cfg.TypedOpts
}
