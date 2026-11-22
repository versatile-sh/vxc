package service_test

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/cache"
	"github.com/versatile-sh/vxc/lint/golang"
	"github.com/versatile-sh/vxc/lint/service"
)

type countingRule struct {
	port.SyntaxRule
	mu   *sync.Mutex
	seen map[string]int
}

func (c countingRule) Check(f port.File, report port.Report) {
	c.mu.Lock()
	c.seen[filepath.Base(f.Path)]++
	c.mu.Unlock()
	c.SyntaxRule.Check(f, report)
}

func (c countingRule) CheckPackage(f port.File, report port.Report) {
	if p, ok := c.SyntaxRule.(port.PackageRule); ok {
		p.CheckPackage(f, report)
	}
}

type fixture struct {
	t     *testing.T
	dir   string
	cache string
	store *cache.Store
	now   time.Time
	salt  cache.Hash
	m     golang.Module
}

func newFixture(t *testing.T, files map[string]string) *fixture {
	t.Helper()
	dir := t.TempDir()
	files["go.mod"] = "module example.com/m\n\ngo 1.22\n"
	for name, body := range files {
		write(t, filepath.Join(dir, name), body)
	}
	f := &fixture{t: t, dir: dir, cache: t.TempDir(), now: time.Now().Add(time.Hour), m: golang.Module{Root: dir, Path: "example.com/m"}}
	store, err := cache.Open(f.cache, func() time.Time { return f.now })
	if err != nil {
		t.Fatal(err)
	}
	f.store = store
	return f
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (f *fixture) files() []string {
	f.t.Helper()
	files, err := golang.Files(f.dir)
	if err != nil {
		f.t.Fatal(err)
	}
	return files
}

func (f *fixture) lint(cached bool) (service.Result, map[string]int) {
	f.t.Helper()
	seen := map[string]int{}
	var mu sync.Mutex
	var rules []port.SyntaxRule
	for _, r := range allRules() {
		rules = append(rules, countingRule{r, &mu, seen})
	}
	opts := service.Options{Rules: rules, Load: golang.Load, Module: f.m, Workers: 4}
	var run *cache.Run
	if cached {
		run = f.store.Begin(f.dir, f.salt)
		opts.Cache = run
	}
	res := service.Lint(f.files(), opts)
	if run != nil {
		if err := run.Close(); err != nil {
			f.t.Fatal(err)
		}
	}
	for name, n := range seen {
		seen[name] = n / len(rules)
	}
	return res, seen
}

func (f *fixture) relinted(want ...string) service.Result {
	f.t.Helper()
	plain, _ := f.lint(false)
	res, seen := f.lint(true)
	if !slices.Equal(plain.Findings, res.Findings) || plain.Bytes != res.Bytes || plain.Excluded != res.Excluded {
		f.t.Fatalf("cached run differs:\n%v\nuncached:\n%v", res.Findings, plain.Findings)
	}
	got := slices.Sorted(func(yield func(string) bool) {
		for name := range seen {
			if !yield(name) {
				return
			}
		}
	})
	slices.Sort(want)
	if !slices.Equal(got, want) {
		f.t.Fatalf("re-linted %v, want %v", got, want)
	}
	return res
}

const (
	undocumented = "package m\n\nfunc A() {}\n"
	documented   = "package m\n\n// A is documented.\nfunc A() {}\n"
)

func TestOnlyFilesThatChangedAreLintedAgain(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "b.go": "package m\n\nfunc B() {}\n", "c.go": "package m\n"})
	f.relinted("a.go", "b.go", "c.go")
	res := f.relinted()
	if res.Cached != 3 {
		t.Fatalf("cached = %d, want 3", res.Cached)
	}
	write(t, filepath.Join(f.dir, "a.go"), documented)
	f.relinted("a.go")
	f.relinted()
}

func TestTouchWithoutAChangeIsAHit(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "b.go": "package m\n"})
	f.relinted("a.go", "b.go")
	later := time.Now().Add(time.Minute)
	if err := os.Chtimes(filepath.Join(f.dir, "a.go"), later, later); err != nil {
		t.Fatal(err)
	}
	f.relinted()
}

func TestAnEditThatKeepsTheSizeAndTheMtimeIsSeen(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": "package m\n\nfunc A() {}\n", "b.go": "package m\n"})
	f.relinted("a.go", "b.go")
	f.relinted()
	path := filepath.Join(f.dir, "a.go")
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	write(t, path, "package m\n\nfunc a() {}\n")
	if err := os.Chtimes(path, fi.ModTime(), fi.ModTime()); err != nil {
		t.Fatal(err)
	}
	if res := f.relinted("a.go"); len(res.Findings) != 0 {
		t.Fatalf("findings = %v, want none", res.Findings)
	}
}

func TestANewSaltLintsEveryFileAgain(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "b.go": "package m\n"})
	f.relinted("a.go", "b.go")
	f.salt = cache.Sum([]byte("another vxlint"))
	f.relinted("a.go", "b.go")
	f.relinted()
}

func TestPackageFindingFollowsTheFilesOfThePackage(t *testing.T) {
	f := newFixture(t, map[string]string{"util/m.go": "package util\n", "util/n.go": "package util\n"})
	first := f.relinted("m.go", "n.go")
	if len(first.Findings) != 1 || filepath.Base(first.Findings[0].Pos.Filename) != "m.go" {
		t.Fatalf("findings = %v", first.Findings)
	}
	write(t, filepath.Join(f.dir, "util", "a.go"), "package util\n")
	added := f.relinted("a.go")
	if len(added.Findings) != 1 || filepath.Base(added.Findings[0].Pos.Filename) != "a.go" {
		t.Fatalf("findings after adding a.go = %v", added.Findings)
	}
	if err := os.Remove(filepath.Join(f.dir, "util", "a.go")); err != nil {
		t.Fatal(err)
	}
	removed := f.relinted()
	if len(removed.Findings) != 1 || filepath.Base(removed.Findings[0].Pos.Filename) != "m.go" {
		t.Fatalf("findings after removing a.go = %v", removed.Findings)
	}
}

func TestExcludedAndBrokenFiles(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "x.go": "//go:build never\n\npackage m\n", "broken.go": "package m\nfunc {\n"})
	f.relinted("a.go")
	res := f.relinted()
	if res.Excluded != 1 || len(res.Errors) != 1 || res.Cached != 2 {
		t.Fatalf("excluded=%d errors=%d cached=%d", res.Excluded, len(res.Errors), res.Cached)
	}
}

func TestCorruptCacheFilesAreIgnoredAndRewritten(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "b.go": "package m\n"})
	f.relinted("a.go", "b.go")
	corrupt := func(sub string) int {
		n := 0
		err := filepath.WalkDir(f.cache, func(p string, d os.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.Contains(p, sub) {
				n++
				return os.WriteFile(p, []byte("garbage"), 0o600)
			}
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if corrupt(string(filepath.Separator)+"index"+string(filepath.Separator)) == 0 {
		t.Fatal("no index written")
	}
	f.relinted("b.go")
	if corrupt(string(filepath.Separator)+"entries"+string(filepath.Separator)) == 0 || corrupt(string(filepath.Separator)+"index"+string(filepath.Separator)) == 0 {
		t.Fatal("no entry written")
	}
	f.relinted("a.go", "b.go")
	f.relinted()
}

func TestConcurrentRunsShareTheStore(t *testing.T) {
	f := newFixture(t, map[string]string{"a.go": undocumented, "b.go": "package m\n", "util/c.go": "package util\n"})
	plain, _ := f.lint(false)
	var wg sync.WaitGroup
	results := make([]service.Result, 8)
	for i := range results {
		wg.Go(func() { results[i], _ = f.lint(true) })
	}
	wg.Wait()
	for _, res := range results {
		if !slices.Equal(res.Findings, plain.Findings) {
			t.Fatalf("concurrent run differs: %v, want %v", res.Findings, plain.Findings)
		}
	}
	f.relinted()
}
