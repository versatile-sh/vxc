package resultcache

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
)

// Sources keys a test binary by what goes into it, so a hit needs no build: the salt, standard packages by path,
// module cache ones by version, the others by every Go, C and assembly file of their directory and their embeds.
type Sources struct {
	ModCache string
	Salt     []string
	memo     map[*load.Package][]byte
}

// Keys returns the key of each test binary in pkgs, by the import path it tests; a binary that links a non-standard
// cgo package, or a file that cannot be read, gets no key and is built and keyed by its bytes instead.
func (s *Sources) Keys(pkgs []*load.Package) map[string]cache.Key {
	s.memo = map[*load.Package][]byte{}
	out := map[string]cache.Key{}
	for _, p := range pkgs {
		tested, isMain := strings.CutSuffix(p.ImportPath, ".test")
		if !isMain || !slices.Equal(p.GoFiles, []string{"_testmain.go"}) {
			continue
		}
		var parts []string
		ok := true
		walk(p, map[*load.Package]bool{p: true}, func(q *load.Package) {
			h, err := s.pkgHash(q)
			if err != nil || q.Err != nil || q.Cgo && !q.Standard {
				ok = false
			}
			parts = append(parts, string(h))
		})
		if !ok {
			continue
		}
		slices.Sort(parts)
		out[tested] = sum(append(append([]string{"vxtest-src-v1"}, s.Salt...), parts...)...)
	}
	return out
}

func walk(main *load.Package, seen map[*load.Package]bool, visit func(*load.Package)) {
	for _, q := range main.Imported {
		if seen[q] {
			continue
		}
		seen[q] = true
		visit(q)
		walk(q, seen, visit)
	}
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
	}
	b := h.Sum(nil)
	if err == nil {
		s.memo[p] = b
	}
	return b, err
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
