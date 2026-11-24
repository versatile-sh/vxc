package resultcache

import (
	"crypto/sha256"
	"fmt"
	"io"
	"math/bits"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
)

// Sources keys a test binary by what goes into it, so a hit needs no build: the salt, standard packages by path,
// module cache ones by version, the others by their Go, C, assembly and embedded files, and with GoMod their go.mod.
type Sources struct {
	ModCache string
	Salt     []string
	GoMod    bool
	memo     map[*load.Package][]byte
	mods     map[string][]byte
}

// Keys returns the key of each test binary in pkgs, by the import path it tests; a binary that links a non-standard
// cgo package, or a file that cannot be read, gets no key and is built and keyed by its bytes instead.
func (s *Sources) Keys(pkgs []*load.Package) map[string]cache.Key {
	s.memo, s.mods = map[*load.Package][]byte{}, map[string][]byte{}
	var mains []*load.Package
	ids := map[*load.Package]int{}
	var all []*load.Package
	var discover func(q *load.Package)
	discover = func(q *load.Package) {
		if _, ok := ids[q]; ok {
			return
		}
		ids[q] = len(all)
		all = append(all, q)
		for _, i := range q.Imported {
			discover(i)
		}
	}
	for _, p := range pkgs {
		if _, isMain := strings.CutSuffix(p.ImportPath, ".test"); isMain && slices.Equal(p.GoFiles, []string{"_testmain.go"}) {
			mains = append(mains, p)
			for _, i := range p.Imported {
				discover(i)
			}
		}
	}
	hashes := make([]string, len(all))
	bad := make([]bool, len(all))
	for i, q := range all {
		h, err := s.pkgHash(q)
		hashes[i] = string(h)
		bad[i] = err != nil || q.Err != nil || q.Cgo && !q.Standard
	}
	order := make([]int, len(all))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return strings.Compare(hashes[a], hashes[b]) })
	rank := make([]int, len(all))
	for r, id := range order {
		rank[id] = r
	}
	words := (len(all) + 63) / 64
	closure := make([][]uint64, len(all))
	spoiled := make([]bool, len(all))
	var build func(id int)
	build = func(id int) {
		if closure[id] != nil {
			return
		}
		closure[id] = make([]uint64, words)
		spoiled[id] = bad[id]
		for _, i := range all[id].Imported {
			j := ids[i]
			build(j)
			closure[id][rank[j]/64] |= 1 << (rank[j] % 64)
			for w, v := range closure[j] {
				closure[id][w] |= v
			}
			spoiled[id] = spoiled[id] || spoiled[j]
		}
	}
	out := map[string]cache.Key{}
	head := append([]string{"vxtest-src-v1"}, s.Salt...)
	for _, p := range mains {
		tested, _ := strings.CutSuffix(p.ImportPath, ".test")
		set := make([]uint64, words)
		ok := true
		for _, i := range p.Imported {
			j := ids[i]
			build(j)
			set[rank[j]/64] |= 1 << (rank[j] % 64)
			for w, v := range closure[j] {
				set[w] |= v
			}
			ok = ok && !spoiled[j]
		}
		if !ok {
			continue
		}
		parts := slices.Clone(head)
		for w, v := range set {
			for ; v != 0; v &= v - 1 {
				parts = append(parts, hashes[order[w*64+bits.TrailingZeros64(v)]])
			}
		}
		out[tested] = sum(parts...)
	}
	return out
}

func (s *Sources) pkgHash(p *load.Package) ([]byte, error) {
	if h, ok := s.memo[p]; ok {
		return h, nil
	}
	h := sha256.New()
	fmt.Fprintf(h, "%s\n%s\n", p.ImportPath, p.Name)
	var err error
	switch {
	case p.Standard:
	case p.Module != nil && p.Module.Version != "" && s.ModCache != "" && strings.HasPrefix(p.Dir, s.ModCache+string(filepath.Separator)):
		fmt.Fprintf(h, "module %s@%s\n", p.Module.Path, p.Module.Version)
	default:
		err = hashFiles(h, p)
		if err == nil && s.GoMod && p.Module != nil && p.Module.Dir != "" {
			err = s.hashGoMod(h, p.Module.Dir)
		}
	}
	b := h.Sum(nil)
	if err == nil {
		s.memo[p] = b
	}
	return b, err
}

func (s *Sources) hashGoMod(h io.Writer, dir string) error {
	b, ok := s.mods[dir]
	if !ok {
		raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			return err
		}
		b, s.mods[dir] = raw, raw
	}
	fmt.Fprintf(h, "go.mod %d\n", len(b))
	_, err := h.Write(b)
	return err
}

// Spawners returns the tested import paths whose test binary links a non-standard package that imports os/exec or
// plugin: what such a run reads through another process or a loaded library is not in its test log.
func Spawners(pkgs []*load.Package) map[string]bool {
	out := map[string]bool{}
	memo := map[*load.Package]bool{}
	var spawns func(q *load.Package) bool
	spawns = func(q *load.Package) bool {
		if v, ok := memo[q]; ok {
			return v
		}
		memo[q] = false
		hit := !q.Standard && (slices.Contains(q.Imports, "os/exec") || slices.Contains(q.Imports, "plugin"))
		for _, i := range q.Imported {
			hit = spawns(i) || hit
		}
		memo[q] = hit
		return hit
	}
	for _, p := range pkgs {
		tested, isMain := strings.CutSuffix(p.ImportPath, ".test")
		if !isMain {
			continue
		}
		for _, i := range p.Imported {
			if spawns(i) {
				out[tested] = true
			}
		}
	}
	return out
}

var buildInputs = map[string]bool{
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".cxx": true, ".hh": true, ".hpp": true, ".hxx": true, ".m": true,
	".s": true, ".S": true, ".sx": true, ".syso": true, ".f": true, ".F": true, ".for": true, ".f90": true, ".swig": true, ".swigcxx": true,
}

func hashFiles(h io.Writer, p *load.Package) error {
	entries, err := os.ReadDir(p.Dir)
	if err != nil {
		return err
	}
	files := slices.Concat(p.GoFiles, p.CgoFiles, p.TestGoFiles, p.XTestGoFiles)
	for _, e := range entries {
		if e.Type().IsRegular() && (buildInputs[filepath.Ext(e.Name())] || filepath.Ext(e.Name()) == ".go") {
			files = append(files, e.Name())
		}
	}
	for _, f := range slices.Concat(p.EmbedFiles, p.TestEmbedFiles, p.XTestEmbeds) {
		files = append(files, filepath.FromSlash(f))
	}
	slices.Sort(files)
	for _, f := range slices.Compact(files) {
		b, err := os.ReadFile(filepath.Join(p.Dir, f))
		if err != nil {
			return err
		}
		fmt.Fprintf(h, "file %s %d\n", filepath.ToSlash(f), len(b))
		if _, err := h.Write(b); err != nil {
			return err
		}
	}
	return nil
}
