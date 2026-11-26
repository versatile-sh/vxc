package app

import (
	"bytes"
	"context"
	"go/build"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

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

// Check runs the golangci-lint formatter name over the Go files under root with the formatters section of the
// golangci-lint configuration at golangci, and returns one finding per file it would change, placed as golangci-lint does.
func Check(root, golangci, name string) ([]port.Finding, error) {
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
	stages := stagesUpTo(cfg, name)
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
	cfg.Enable = stages
	pipe, err := pipeline(cfg, proj, src, false)
	if err != nil {
		return nil, err
	}
	var before *format.Pipeline
	if len(stages) > 1 {
		cfg.Enable = stages[:len(stages)-1]
		if before, err = pipeline(cfg, proj, src, false); err != nil {
			return nil, err
		}
	}
	var mu sync.Mutex
	var found []port.Finding
	var failures []error
	var walkErr error
	engine.RunFeed(func(emit func(string)) {
		packages := &packageFiles{root: absRoot, modules: map[string]bool{}}
		walkErr = walk.Each([]string{absRoot}, func(p string) bool {
			if !packages.contains(p) {
				return true
			}
			rel, err := filepath.Rel(base, filepath.FromSlash(p))
			return err == nil && cfg.Excluded(filepath.ToSlash(rel))
		}, func(f walk.File) { emit(f.Path) })
	}, runtime.GOMAXPROCS(0), func() *format.Checker { return &format.Checker{} }, func(c *format.Checker, path string) {
		f, err := checkFile(pipe, before, c, cfg, path, name)
		mu.Lock()
		defer mu.Unlock()
		if err != nil {
			failures = append(failures, err)
		} else if f != nil {
			found = append(found, *f)
		}
	})
	if walkErr != nil {
		return nil, walkErr
	}
	if len(failures) > 0 {
		return nil, failures[0]
	}
	slices.SortFunc(found, func(a, b port.Finding) int { return strings.Compare(a.Pos.Filename, b.Pos.Filename) })
	return found, nil
}

type packageFiles struct {
	root    string
	modules map[string]bool
}

func (p *packageFiles) contains(path string) bool {
	if ok, err := build.Default.MatchFile(filepath.Dir(path), filepath.Base(path)); err != nil || !ok {
		return false
	}
	for dir := filepath.Dir(path); dir != p.root && len(dir) > len(p.root); dir = filepath.Dir(dir) {
		if strings.HasPrefix(filepath.Base(dir), "_") || p.module(dir) {
			return false
		}
	}
	return true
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

func stagesUpTo(cfg *config.Config, name string) []string {
	var out []string
	for _, n := range config.Order {
		if cfg.Enabled(n) {
			out = append(out, n)
		}
		if n == name {
			break
		}
	}
	return out
}

func checkFile(pipe, before *format.Pipeline, c *format.Checker, cfg *config.Config, path, name string) (*port.Finding, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	src, err := c.ReadFile(path, info.Size())
	if err != nil {
		return nil, err
	}
	if walk.Generated(cfg.Exclusions.Generated, path, src) {
		return nil, nil
	}
	res, err := pipe.FileWith(context.Background(), c, path, src, false, false)
	if err != nil {
		return nil, err
	}
	after, prior := outputOf(res, src), src
	if before != nil {
		r, err := before.FileWith(context.Background(), c, path, src, false, false)
		if err != nil {
			return nil, err
		}
		prior = outputOf(r, src)
	}
	if bytes.Equal(prior, after) {
		return nil, nil
	}
	line := ownLine(diff.Diff("a", src, "b", after), diff.Diff("a", src, "b", prior))
	if line == 0 {
		return nil, nil
	}
	return &port.Finding{Pos: token.Position{Filename: path, Line: line, Column: 1}, Rule: name, Message: unformattedMessage}, nil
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

func ownLine(after, prior []byte) int {
	taken := startLines(prior)
	for _, l := range startLines(after) {
		if !slices.Contains(taken, l) {
			return l
		}
	}
	return 0
}
