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
	for _, p := range pkgs {
		tested, isMain := strings.CutSuffix(p.ImportPath, ".test")
		if !isMain {
			continue
		}
		walk(p, map[*load.Package]bool{p: true}, func(q *load.Package) {
			if !q.Standard && (slices.Contains(q.Imports, "os/exec") || slices.Contains(q.Imports, "plugin")) {
				out[tested] = true
			}
		})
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
