package app

import (
	"bytes"
	"context"
	"errors"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	gofumpt "mvdan.cc/gofumpt/format"

	"github.com/versatile-sh/vxc/fmt/cache"
	"github.com/versatile-sh/vxc/fmt/config"
	"github.com/versatile-sh/vxc/fmt/format"
	"github.com/versatile-sh/vxc/fmt/gomod"
	"github.com/versatile-sh/vxc/fmt/internal/diff"
	"github.com/versatile-sh/vxc/fmt/migrate"
	"github.com/versatile-sh/vxc/fmt/walk"
	"github.com/versatile-sh/vxc/kit/engine"
	"github.com/versatile-sh/vxc/kit/port"
)

const unformattedMessage = "File is not properly formatted"

// AnalyzerError is a formatter golangci-lint run cannot create from its settings: Text is the line it logs before it
// exits with ExitStatus.
type AnalyzerError struct{ Text string }

// Error returns Text.
func (e *AnalyzerError) Error() string { return e.Text }

// ExitStatus is golangci-lint's exit status for a formatter it cannot create.
func (e *AnalyzerError) ExitStatus() int { return 3 }

// Check returns one finding per change the golangci-lint formatter name alone would make to each Go file under root,
// placed as golangci-lint does, skipping generated files by the linters.exclusions.generated mode generated.
func Check(root, golangci, name, generated string) ([]port.Finding, error) {
	res, err := migrate.Migrate(golangci)
	if err != nil {
		return nil, err
	}
	if res.Config == "" {
		return nil, nil
	}
	cfg, err := config.Parse([]byte(res.Config))
	if err != nil {
		return nil, err
	}
	if !cfg.Enabled(name) {
		return nil, nil
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	base, err := filepath.Abs(filepath.Dir(golangci))
	if err != nil {
		return nil, err
	}
	proj, err := gomod.Load(goEnv(os.Getenv), absRoot)
	if err != nil {
		return nil, err
	}
	cacheDir := os.Getenv("VXFMT_CACHE")
	if dir, err := os.UserCacheDir(); cacheDir == "" && err == nil {
		cacheDir = filepath.Join(dir, "vxc", "fmt")
	}
	idx := &gomod.Index{Dir: cacheDir}
	src := &gomod.Source{Project: proj, Index: idx}
	cfg.Enable = []string{name}
	if err := golangciLocalModule(cfg, absRoot); err != nil {
		return nil, err
	}
	if name == config.GoFumpt {
		if cfg.Settings.GoFumpt.LangVersion, _ = langVersion(absRoot, res.RunGo); cfg.Settings.GoFumpt.LangVersion != "" {
			cfg.Settings.GoFumpt.LangVersion = "go" + strings.TrimPrefix(cfg.Settings.GoFumpt.LangVersion, "go")
		}
	}
	pipe, err := pipeline(cfg, proj, src, false)
	if gse := (*gciSectionsError)(nil); errors.As(err, &gse) {
		return nil, &AnalyzerError{Text: `level=error msg="[linter] ` + name + `: create analyzer: ` + gse.err.Error() + `"`}
	}
	if err != nil {
		return nil, err
	}
	var fumpt *gofumpt.Options
	if name == config.GoFumpt {
		g := cfg.Settings.GoFumpt
		fumpt = &gofumpt.Options{LangVersion: g.LangVersion, ModulePath: g.ModulePath,
			Extra: gofumpt.Extra{GroupParams: g.Extra.GroupParams, ClotheReturns: g.Extra.ClotheReturns, BalanceCalls: g.Extra.BalanceCalls}}
	}
	var clean *cache.Cache
	if cacheDir != "" {
		clean = cache.Open(cacheDir, strings.Join([]string{"check", Version, Pins, runtime.Version(), name, generated, cfg.Hash(), proj.Hash, proj.Env.GOOS, proj.Env.GOARCH}, "\x00"), time.Now)
	}
	walked := map[string]bool{}
	var mu sync.Mutex
	var found []port.Finding
	var failures []error
	broken := map[string]bool{}
	var walkErr error
	engine.RunFeed(func(emit func(string)) {
		packages := &packageFiles{root: absRoot, modules: map[string]bool{}, cgo: proj.Env.CgoEnabled, ctxt: buildContext(res.BuildTags)}
		walkErr = walk.EachLinked([]string{absRoot}, func(p string) bool {
			if !packages.contains(p) {
				return true
			}
			rel, err := filepath.Rel(base, filepath.FromSlash(p))
			return err == nil && cfg.Excluded(filepath.ToSlash(rel))
		}, func(f walk.File) {
			walked[f.Path] = true
			emit(f.Path)
		})
	}, runtime.GOMAXPROCS(0), func() *format.Checker { return &format.Checker{} }, func(c *format.Checker, path string) {
		fs, err := checkFile(pipe, fumpt, clean, c, generated, path, name)
		mu.Lock()
		defer mu.Unlock()
		switch {
		case isSyntaxError(path, err):
			broken[filepath.Dir(path)] = true
		case err != nil:
			failures = append(failures, err)
		default:
			found = append(found, fs...)
		}
	})
	if walkErr != nil {
		return nil, walkErr
	}
	if len(failures) > 0 {
		return nil, failures[0]
	}
	if clean != nil {
		_ = clean.Save(func(p string) bool { return walked[p] || !strings.HasPrefix(p, absRoot+string(filepath.Separator)) })
	}
	found = slices.DeleteFunc(found, func(f port.Finding) bool { return broken[filepath.Dir(f.Pos.Filename)] })
	slices.SortStableFunc(found, func(a, b port.Finding) int {
		if c := strings.Compare(a.Pos.Filename, b.Pos.Filename); c != 0 {
			return c
		}
		return a.Pos.Line - b.Pos.Line
	})
	return found, nil
}

type packageFiles struct {
	root    string
	modules map[string]bool
	cgo     bool
	ctxt    build.Context
}

func (p *packageFiles) contains(path string) bool {
	if ok, err := p.ctxt.MatchFile(filepath.Dir(path), filepath.Base(path)); err != nil || !ok {
		return false
	}
	if !p.cgo && importsC(path) {
		return false
	}
	for dir := filepath.Dir(path); dir != p.root && len(dir) > len(p.root); dir = filepath.Dir(dir) {
		if strings.HasPrefix(filepath.Base(dir), "_") || p.module(dir) {
			return false
		}
	}
	return true
}

func buildContext(tags []string) build.Context {
	ctxt := build.Default
	ctxt.BuildTags = slices.Concat(ctxt.BuildTags, tags)
	return ctxt
}

func importsC(path string) bool {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly|parser.SkipObjectResolution)
	if err != nil {
		return false
	}
	for _, im := range f.Imports {
		if im.Path.Value == `"C"` {
			return true
		}
	}
	return false
}

func (p *packageFiles) module(dir string) bool {
	has, ok := p.modules[dir]
	if !ok {
		_, err := os.Stat(filepath.Join(dir, "go.mod"))
		has = err == nil
		p.modules[dir] = has
	}
	return has
}

func outputOf(r format.Result, src []byte) []byte {
	if r.Changed {
		return r.Out
	}
	return src
}

func isSyntaxError(path string, err error) bool {
	if err == nil {
		return false
	}
	src, rerr := os.ReadFile(filepath.Clean(path))
	if rerr != nil {
		return false
	}
	_, perr := parser.ParseFile(token.NewFileSet(), path, src, parser.SkipObjectResolution)
	return perr != nil
}

func checkFile(pipe *format.Pipeline, fumpt *gofumpt.Options, clean *cache.Cache, c *format.Checker, generated, path, name string) ([]port.Finding, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if clean != nil && clean.Stat(path, info, false) == cache.Clean {
		return nil, nil
	}
	src, err := c.ReadFile(path, info.Size())
	if err != nil {
		return nil, err
	}
	var key cache.Key
	if clean != nil {
		key = clean.ContentKey(modHash(pipe, path), src)
		if clean.Content(path, info, key, false) == cache.Clean {
			return nil, nil
		}
	}
	if walk.Generated(generated, path, src) {
		if clean != nil {
			clean.Put(path, info, key, true, cache.Any)
		}
		return nil, nil
	}
	after, local, err := formatFile(pipe, fumpt, c, path, src)
	if err != nil {
		return nil, err
	}
	if bytes.Equal(src, after) {
		if clean != nil {
			clean.Put(path, info, key, local, cache.Any)
		}
		return nil, nil
	}
	if clean != nil {
		clean.Forget(path)
	}
	var out []port.Finding
	for _, line := range startLines(diff.Diff("a", src, "b", after)) {
		out = append(out, port.Finding{Pos: token.Position{Filename: path, Line: line, Column: 1}, Rule: name, Message: unformattedMessage})
	}
	return out, nil
}

var formatFile = formatted

func formatted(pipe *format.Pipeline, fumpt *gofumpt.Options, c *format.Checker, path string, src []byte) ([]byte, bool, error) {
	if fumpt != nil {
		out, err := gofumpt.Source(src, *fumpt)
		return out, true, err
	}
	res, err := pipe.FileWith(context.Background(), c, path, src, false, false)
	if err != nil {
		return nil, false, err
	}
	return outputOf(res, src), res.Local, nil
}

func modHash(pipe *format.Pipeline, path string) string {
	if gm := pipe.Project.ModFor(filepath.Dir(path)); gm != nil {
		return gm.Hash
	}
	return ""
}

type chunk struct{ old, deleted, new, added int }

func chunksOf(unified []byte) []chunk {
	var out []chunk
	_, body, ok := strings.Cut(string(unified), "\n@@ -")
	for ok {
		var hunk, rest string
		hunk, body, _ = strings.Cut(body, "\n")
		start, after, _ := strings.Cut(hunk, ",")
		_, after, _ = strings.Cut(after, " +")
		newStart, _, _ := strings.Cut(after, ",")
		o, _ := strconv.Atoi(start)
		n, _ := strconv.Atoi(newStart)
		rest, body, ok = strings.Cut(body, "\n@@ -")
		var open *chunk
		for _, l := range strings.Split(rest, "\n") {
			switch {
			case strings.HasPrefix(l, "-"), strings.HasPrefix(l, "+"):
				if open == nil {
					out = append(out, chunk{old: o, new: n})
					open = &out[len(out)-1]
				}
				if l[0] == '-' {
					open.deleted++
					o++
				} else {
					open.added++
					n++
				}
			case strings.HasPrefix(l, " "):
				open = nil
				o++
				n++
			}
		}
	}
	return out
}

func startLines(unified []byte) []int {
	var out []int
	for _, c := range chunksOf(unified) {
		if c.deleted == 0 {
			out = append(out, max(c.old-1, 1))
		} else {
			out = append(out, c.old)
		}
	}
	return out
}
