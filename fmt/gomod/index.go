package gomod

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/fmt/internal/frame"
	"github.com/versatile-sh/vxc/fmt/internal/goimports"
)

// Pkg is a package directory found under an index root, with its import path.
type Pkg struct {
	Dir        string
	ImportPath string
}

type exports struct {
	Name string
	Syms []string
	Err  string
}

type entry struct {
	Pkgs    []Pkg
	Names   map[string]string
	Exports map[string]exports
	dirty   bool
}

// Index lists the packages under a root and their names and exports; roots that never change, such as module cache
// directories, persist under Dir across runs.
type Index struct {
	Dir   string
	mu    sync.Mutex
	roots map[string]*entry
}

func (x *Index) file(root string) string {
	sum := sha256.Sum256([]byte(root))
	return filepath.Join(x.Dir, "index", hex.EncodeToString(sum[:16])+".bin")
}

func (x *Index) entry(root, prefix string, cached bool) *entry {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.roots == nil {
		x.roots = map[string]*entry{}
	}
	if e, ok := x.roots[root]; ok {
		return e
	}
	e := &entry{}
	if cached && x.Dir != "" {
		if r, err := frame.Load(x.file(root), magic); err == nil {
			if d := decodeEntry(r); r.Err() == nil {
				e = d
			}
		}
	}
	if e.Pkgs == nil {
		e.Pkgs = walkPackages(root, prefix)
		e.dirty = true
	}
	if e.Names == nil {
		e.Names = map[string]string{}
	}
	if e.Exports == nil {
		e.Exports = map[string]exports{}
	}
	x.roots[root] = e
	return e
}

// Packages returns the package directories under root; prefix is the import path of root.
func (x *Index) Packages(root, prefix string, cached bool) []Pkg {
	return x.entry(root, prefix, cached).Pkgs
}

func (x *Index) owner(dir string) *entry {
	x.mu.Lock()
	defer x.mu.Unlock()
	best := ""
	for r := range x.roots {
		if (dir == r || strings.HasPrefix(dir, r+string(filepath.Separator))) && len(r) > len(best) {
			best = r
		}
	}
	return x.roots[best]
}

// Name returns the declared package name of dir, as goimports reads it, or "" when dir has no importable package.
func (x *Index) Name(dir string, _ bool) string {
	e := x.owner(dir)
	if e != nil {
		x.mu.Lock()
		n, ok := e.Names[dir]
		x.mu.Unlock()
		if ok {
			return n
		}
	}
	n, _ := goimports.PackageDirName(dir)
	if e != nil {
		x.mu.Lock()
		e.Names[dir] = n
		e.dirty = true
		x.mu.Unlock()
	}
	return n
}

// Exports returns the package name and exported names of dir under bctx, as goimports loads them.
func (x *Index) Exports(ctx context.Context, bctx *build.Context, dir string, includeTest, cached bool) (string, []string, error) {
	key := dir
	if includeTest {
		key += "\x00test"
	}
	e := x.owner(dir)
	if cached && e != nil {
		x.mu.Lock()
		ex, ok := e.Exports[key]
		x.mu.Unlock()
		if ok {
			if ex.Err != "" {
				return "", nil, indexError(ex.Err)
			}
			return ex.Name, ex.Syms, nil
		}
	}
	name, syms, err := goimports.LoadExports(ctx, bctx, dir, includeTest)
	if cached && e != nil && ctx.Err() == nil {
		ex := exports{Name: name, Syms: syms}
		if err != nil {
			ex.Err = err.Error()
		}
		x.mu.Lock()
		e.Exports[key] = ex
		e.dirty = true
		x.mu.Unlock()
	}
	return name, syms, err
}

type indexError string

func (e indexError) Error() string { return string(e) }

// Flush writes the changed entries of the persistent roots under Dir.
func (x *Index) Flush(cachedRoot func(string) bool) error {
	if x.Dir == "" {
		return nil
	}
	x.mu.Lock()
	defer x.mu.Unlock()
	for root, e := range x.roots {
		if !e.dirty || !cachedRoot(root) {
			continue
		}
		if err := encodeEntry(e).Save(x.file(root)); err != nil {
			return err
		}
		e.dirty = false
	}
	return nil
}

const magic = "vxix1"

func decodeEntry(r *frame.Reader) *entry {
	e := &entry{}
	if n := r.Count(); n > 0 {
		e.Pkgs = make([]Pkg, n)
		for i := range e.Pkgs {
			e.Pkgs[i] = Pkg{Dir: r.String(), ImportPath: r.String()}
		}
	}
	e.Names = make(map[string]string)
	for range r.Count() {
		k := r.String()
		e.Names[k] = r.String()
	}
	e.Exports = make(map[string]exports)
	for range r.Count() {
		k := r.String()
		x := exports{Name: r.String(), Err: r.String()}
		if n := r.Count(); n > 0 {
			x.Syms = make([]string, n)
			for i := range x.Syms {
				x.Syms[i] = r.String()
			}
		}
		e.Exports[k] = x
	}
	return e
}

func encodeEntry(e *entry) *frame.Writer {
	w := frame.NewWriter(magic)
	w.Uint(uint64(len(e.Pkgs)))
	for _, p := range e.Pkgs {
		w.String(p.Dir)
		w.String(p.ImportPath)
	}
	w.Uint(uint64(len(e.Names)))
	for k, v := range e.Names {
		w.String(k)
		w.String(v)
	}
	w.Uint(uint64(len(e.Exports)))
	for k, x := range e.Exports {
		w.String(k)
		w.String(x.Name)
		w.String(x.Err)
		w.Uint(uint64(len(x.Syms)))
		for _, s := range x.Syms {
			w.String(s)
		}
	}
	return w
}

func walkPackages(root, prefix string) []Pkg {
	var out []Pkg
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			return nil
		}
		if path != root {
			name := d.Name()
			if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata" || name == "vendor" && !strings.HasSuffix(root, "vendor") {
				return filepath.SkipDir
			}
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil && !strings.HasSuffix(root, "vendor") {
				return filepath.SkipDir
			}
		}
		if !isGoDir(path) {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		ip := filepath.ToSlash(rel)
		switch {
		case ip == ".":
			ip = prefix
		case prefix != "":
			ip = prefix + "/" + ip
		}
		if ip != "" {
			out = append(out, Pkg{Dir: path, ImportPath: ip})
		}
		return nil
	})
	return out
}

func isGoDir(dir string) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".go") {
			return true
		}
	}
	return false
}
