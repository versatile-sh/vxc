// Package cover bounds what the subprocesses of a test can read in the work tree, so a package that starts processes
// is keyed by that part of the tree and not by all of it.
package cover

import (
	"crypto/sha256"
	"encoding/hex"
	"go/parser"
	"go/token"
	"hash"
	"io"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/gitdiff"
)

// Index classifies a work tree for the packages of one load: a subprocess may read any file, so a key leaves out
// only the Go sources of packages that no test binary and no main package links.
type Index struct {
	tree      gitdiff.Tree
	byPath    map[string]*load.Package
	dirs      map[*load.Package]string
	loaded    map[string]bool
	goDirs    []string
	mains     map[string]bool
	whole     bool
	always    [sha256.Size]byte
	dirs256   map[string][sha256.Size]byte
	order     []string
	wholeOnce sync.Once
	wholeKey  string
}

// New indexes tree for pkgs, every package of the load. When it cannot tell which Go sources are unreachable (a load
// error in a main package, a main package outside the load) every key covers the whole tree.
func New(tree gitdiff.Tree, pkgs []*load.Package) *Index {
	root := resolveLinks(tree.Root)
	ix := &Index{tree: tree, byPath: map[string]*load.Package{}, dirs: map[*load.Package]string{}, loaded: map[string]bool{}, mains: map[string]bool{}}
	for _, p := range pkgs {
		ix.byPath[p.ImportPath] = p
		if p.Dir != "" {
			ix.dirs[p] = resolveLinks(p.Dir)
			ix.loaded[ix.dirs[p]] = true
		}
	}
	ix.goDirs = make([]string, len(tree.Files))
	for i, f := range tree.Files {
		if strings.HasSuffix(f.Path, ".go") {
			ix.goDirs[i] = filepath.Join(root, filepath.FromSlash(path.Dir(f.Path)))
		}
	}
	for _, p := range pkgs {
		if isMain(p) && (p.Err != nil || !ix.reach(p, ix.mains)) {
			ix.whole = true
		}
	}
	ix.whole = ix.whole || ix.hiddenMain()
	ix.digest()
	return ix
}

func writeLine(h hash.Hash, f gitdiff.File) {
	_, _ = io.WriteString(h, f.Path)
	h.Write([]byte{0})
	_, _ = io.WriteString(h, f.Sum)
	h.Write([]byte{'\n'})
}

func (ix *Index) digest() {
	always := sha256.New()
	perDir := map[string]hash.Hash{}
	for i, f := range ix.tree.Files {
		d := ix.goDirs[i]
		if d == "" || !ix.loaded[d] {
			writeLine(always, f)
			continue
		}
		h := perDir[d]
		if h == nil {
			h = sha256.New()
			perDir[d] = h
		}
		writeLine(h, f)
	}
	always.Sum(ix.always[:0])
	ix.dirs256 = make(map[string][sha256.Size]byte, len(perDir))
	for d, h := range perDir {
		var sum [sha256.Size]byte
		h.Sum(sum[:0])
		ix.dirs256[d] = sum
	}
	ix.order = slices.Sorted(maps.Keys(ix.dirs256))
}

// Key digests the tree for the test binary of tested: every file but the Go sources of packages that neither it nor
// a main package links; anything it cannot classify digests the whole tree.
func (ix *Index) Key(tested string) string {
	var reach map[string]bool
	if t, ok := ix.byPath[tested+".test"]; ok && !ix.whole {
		reach = maps.Clone(ix.mains)
		if !ix.reach(t, reach) {
			reach = nil
		}
	}
	if reach == nil {
		ix.wholeOnce.Do(func() { ix.wholeKey = ix.digestOf(nil) })
		return ix.wholeKey
	}
	return ix.digestOf(reach)
}

func (ix *Index) digestOf(reach map[string]bool) string {
	h := sha256.New()
	h.Write(ix.always[:])
	for _, d := range ix.order {
		if reach != nil && !reach[d] {
			continue
		}
		_, _ = io.WriteString(h, d)
		h.Write([]byte{0})
		sum := ix.dirs256[d]
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

func isMain(p *load.Package) bool {
	return p.Name == "main" && !p.Standard && p.ForTest == "" && !strings.HasSuffix(p.ImportPath, ".test")
}

func (ix *Index) reach(p *load.Package, into map[string]bool) bool {
	seen := map[*load.Package]bool{}
	ok := true
	var visit func(*load.Package)
	visit = func(q *load.Package) {
		if seen[q] {
			return
		}
		seen[q] = true
		ok = ok && q.Err == nil
		if d, has := ix.dirs[q]; has && !q.Standard {
			into[d] = true
		}
		for _, i := range q.Imported {
			visit(i)
		}
	}
	visit(p)
	return ok
}

func (ix *Index) hiddenMain() bool {
	for i, f := range ix.tree.Files {
		d := ix.goDirs[i]
		if d == "" || ix.loaded[d] || strings.HasSuffix(f.Path, "_test.go") || ignoredDir(f.Path) {
			continue
		}
		if name, err := packageName(filepath.Join(ix.tree.Root, filepath.FromSlash(f.Path))); err != nil || name == "main" {
			return true
		}
	}
	return false
}

func ignoredDir(file string) bool {
	for e := range strings.SplitSeq(path.Dir(file), "/") {
		if e != "." && (e == "testdata" || strings.HasPrefix(e, "_") || strings.HasPrefix(e, ".")) {
			return true
		}
	}
	return false
}

func packageName(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 16<<10))
	if err != nil {
		return "", err
	}
	parsed, err := parser.ParseFile(token.NewFileSet(), file, b, parser.PackageClauseOnly)
	if err != nil {
		return "", err
	}
	return parsed.Name.Name, nil
}

func resolveLinks(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
