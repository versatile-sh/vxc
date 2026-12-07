package typed

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/lint/gocmd"
)

// CachedList is a Loader that keeps the go list result in a Store, keyed on the environment, the module files and the
// header of every .go file under the mutable module roots, so a new import, build line, file or package lists again.
type CachedList struct {
	List  Lister
	Store cache.Store
	// Index, when set, keeps each file's hashes under its stat, so an unchanged file is neither read nor parsed.
	Index *cache.Files
}

// Lister is a Loader in two steps, so a listing can be cached between them: the environment, then the packages.
type Lister interface {
	Loader
	Env(ctx context.Context, dir string) (Env, error)
	List(ctx context.Context, dir string, patterns []string) ([]*Package, error)
}

type listRoots struct{ Roots []string }

// Compile passes to the wrapped loader when it can run the cgo preprocessor.
func (c CachedList) Compile(ctx context.Context, dir string, paths []string) (map[string][]string, error) {
	if cc, ok := any(c.List).(Compiler); ok {
		return cc.Compile(ctx, dir, paths)
	}
	return nil, errors.New("the loader cannot run the cgo preprocessor")
}

// Load returns the cached listing when nothing it depends on changed, or runs go list and caches its result.
func (c CachedList) Load(ctx context.Context, dir string, patterns []string) (Env, []*Package, error) {
	env, err := c.List.Env(ctx, dir)
	if err != nil {
		return env, nil, err
	}
	var b bytes.Buffer
	write(&b, schema, "list", env.GoVersion, env.GOOS, env.GOARCH, env.CgoEnabled, env.GoFlags, env.Experiment, env.GOROOT, env.ModCache, env.GoMod, env.GoWork, strings.Join(env.Tags, ","), dir)
	write(&b, patterns...)
	for _, f := range moduleFiles(env) {
		data, _ := os.ReadFile(f)
		write(&b, f, string(data))
	}
	k1 := cache.Key(sha256.Sum256(b.Bytes()))
	var known listRoots
	var knownSums map[string]fileSums
	if raw, ok, _ := c.Store.Get(k1); ok {
		var r listRoots
		if gob.NewDecoder(bytes.NewReader(raw)).Decode(&r) == nil {
			sums, k2, err := c.manifest(k1, r.Roots)
			if err == nil {
				known, knownSums = r, sums
			}
			if raw, ok, _ := c.Store.Get(k2); ok && err == nil {
				if pkgs, ok := decodePackages(raw); ok {
					attach(pkgs, sums)
					return env, pkgs, nil
				}
			}
		}
	}
	pkgs, err := c.List.List(ctx, dir, patterns)
	if err != nil {
		return env, nil, err
	}
	roots := mutableRoots(env, pkgs)
	var k2 cache.Key
	sums := knownSums
	if sums != nil && slices.Equal(roots, known.Roots) {
		k2 = manifestKey(k1, sums)
	} else {
		sums, k2, _ = c.manifest(k1, roots)
	}
	if sums != nil && !slices.ContainsFunc(pkgs, func(p *Package) bool { return p.Error != nil }) {
		var rb bytes.Buffer
		if pb, err := encodePackages(pkgs); err == nil && gob.NewEncoder(&rb).Encode(listRoots{roots}) == nil {
			_ = c.Store.Put(k2, pb)
			_ = c.Store.Put(k1, rb.Bytes())
		}
	}
	attach(pkgs, sums)
	return env, pkgs, nil
}

func moduleFiles(env Env) []string {
	var out []string
	if env.GoMod != "" && env.GoMod != os.DevNull {
		out = append(out, env.GoMod, filepath.Join(filepath.Dir(env.GoMod), "go.sum"))
	}
	if env.GoWork != "" && env.GoWork != "off" {
		out = append(out, env.GoWork, env.GoWork+".sum")
	}
	return out
}

func mutableRoots(env Env, pkgs []*Package) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range pkgs {
		if p.Standard {
			continue
		}
		dir := p.Dir
		if m := p.Module; m != nil && m.Dir != "" {
			dir = m.Dir
		}
		if dir == "" || env.ModCache != "" && strings.HasPrefix(dir, env.ModCache+string(filepath.Separator)) {
			continue
		}
		if !seen[dir] {
			seen[dir] = true
			out = append(out, dir)
		}
	}
	slices.Sort(out)
	return out
}

func (c CachedList) manifest(k1 cache.Key, roots []string) (map[string]fileSums, cache.Key, error) {
	var files []string
	var owner []int
	for ri, r := range roots {
		err := filepath.WalkDir(r, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if p != r && (name == "testdata" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || slices.Contains(roots, p)) {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, ".go") || d.Name() == "go.mod" || d.Name() == "go.sum" || d.Name() == "modules.txt" {
				files = append(files, p)
				owner = append(owner, ri)
			}
			return nil
		})
		if err != nil {
			return nil, cache.Key{}, err
		}
	}
	runs := make([]*cache.Run, len(roots))
	if c.Index != nil {
		for i, r := range roots {
			runs[i] = c.Index.Begin(r, gocmd.ManifestSalt)
		}
	}
	got := make([]fileSums, len(files))
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	next := make(chan int, len(files))
	for i := range files {
		next <- i
	}
	close(next)
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			fset := token.NewFileSet()
			for i := range next {
				s, _, err := gocmd.FileSums(runs[owner[i]], fset, files[i])
				got[i], errs[i] = fileSums{s.Sum, s.Head}, err
			}
		})
	}
	wg.Wait()
	for _, r := range runs {
		if r != nil {
			_ = r.Close()
		}
	}
	if err := errors.Join(errs...); err != nil {
		return nil, cache.Key{}, err
	}
	out := make(map[string]fileSums, len(files))
	for i, f := range files {
		out[f] = got[i]
	}
	return out, manifestKey(k1, out), nil
}

type fileSums struct{ sum, head cache.Key }

func manifestKey(k1 cache.Key, sums map[string]fileSums) cache.Key {
	files := slices.Sorted(maps.Keys(sums))
	var b bytes.Buffer
	b.Write(k1[:])
	for _, f := range files {
		h := sums[f].head
		write(&b, f, string(h[:]))
	}
	return sha256.Sum256(b.Bytes())
}

func attach(pkgs []*Package, sums map[string]fileSums) {
	for _, p := range pkgs {
		var got []cache.Key
		for _, name := range slices.Concat(p.GoFiles, p.CgoFiles) {
			s, ok := sums[filepath.Join(p.Dir, name)]
			if !ok {
				got = nil
				break
			}
			got = append(got, s.sum)
		}
		p.Sums = got
	}
}
