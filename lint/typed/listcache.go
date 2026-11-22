package typed

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/gob"
	"errors"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/cache"
)

// CachedList is a Loader that keeps the go list result in a Store, keyed on the environment, the module files and the
// header of every .go file under the mutable module roots, so a new import, build line, file or package lists again.
type CachedList struct {
	List  Lister
	Store cache.Store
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
	if raw, ok, _ := c.Store.Get(k1); ok {
		var r listRoots
		if gob.NewDecoder(bytes.NewReader(raw)).Decode(&r) == nil {
			sums, k2, err := manifest(k1, r.Roots)
			if raw, ok, _ := c.Store.Get(k2); ok && err == nil {
				var pkgs []*Package
				if gob.NewDecoder(bytes.NewReader(raw)).Decode(&pkgs) == nil {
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
	sums, k2, err := manifest(k1, roots)
	if err == nil && !slices.ContainsFunc(pkgs, func(p *Package) bool { return p.Error != nil }) {
		var rb, pb bytes.Buffer
		if gob.NewEncoder(&rb).Encode(listRoots{roots}) == nil && gob.NewEncoder(&pb).Encode(pkgs) == nil {
			_ = c.Store.Put(k2, pb.Bytes())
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

func manifest(k1 cache.Key, roots []string) (map[string]cache.Key, cache.Key, error) {
	var files []string
	for _, r := range roots {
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
			}
			return nil
		})
		if err != nil {
			return nil, cache.Key{}, err
		}
	}
	slices.Sort(files)
	sums := make([]cache.Key, len(files))
	errs := make([]error, len(files))
	var wg sync.WaitGroup
	next := make(chan int, len(files))
	for i := range files {
		next <- i
	}
	close(next)
	heads := make([]cache.Key, len(files))
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			fset := token.NewFileSet()
			for i := range next {
				data, err := os.ReadFile(files[i])
				sums[i], errs[i] = sha256.Sum256(data), err
				heads[i] = sha256.Sum256(header(fset, files[i], data))
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, cache.Key{}, err
	}
	var b bytes.Buffer
	b.Write(k1[:])
	out := make(map[string]cache.Key, len(files))
	for i, f := range files {
		write(&b, f, string(heads[i][:]))
		out[f] = sums[i]
	}
	return out, sha256.Sum256(b.Bytes()), nil
}

// header returns the part of a Go file that a listing reads: build lines, package clause, cgo preamble and imports, or
// the whole file when it imports embed, does not parse, or is not a .go file.
func header(fset *token.FileSet, name string, src []byte) []byte {
	if !strings.HasSuffix(name, ".go") {
		return src
	}
	f, err := parser.ParseFile(fset, name, src, parser.ImportsOnly)
	if err != nil {
		return src
	}
	for _, imp := range f.Imports {
		if path, _ := strconv.Unquote(imp.Path.Value); path == "embed" {
			return src
		}
	}
	end := f.Name.End()
	if n := len(f.Decls); n > 0 {
		end = f.Decls[n-1].End()
	}
	return src[:end-f.FileStart]
}

func attach(pkgs []*Package, sums map[string]cache.Key) {
	for _, p := range pkgs {
		var got []cache.Key
		for _, name := range slices.Concat(p.GoFiles, p.CgoFiles) {
			s, ok := sums[filepath.Join(p.Dir, name)]
			if !ok {
				got = nil
				break
			}
			got = append(got, s)
		}
		p.Sums = got
	}
}
