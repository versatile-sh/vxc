package app

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/goenv"
)

var (
	errNotTracked = errors.New("an input of the listing cannot be tracked")
	versionStores = []string{".git", ".hg", ".svn", ".bzr"}
	moduleInputs  = []string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}
	unlistedDirs  = []string{"vendor", "testdata"}
	constrained   = []string{".c", ".cc", ".cpp", ".cxx", ".m", ".h", ".hh", ".hpp", ".hxx", ".f", ".F", ".for", ".f90", ".s", ".S", ".sx", ".swig", ".swigcxx"}
)

type cleanListing struct {
	memo  *parseMemo
	tests bool
	roots []string
	files []string
	sums  []string
	key   cache.Hash
	state cache.Hash
}

func (m *parseMemo) listing(p peer, patterns []string) *cleanListing {
	if m.run == nil {
		return nil
	}
	dir := ""
	if !insideModule(p.modRoot) {
		dir = p.root
	}
	dir, err := filepath.Abs(dir)
	if err != nil || !plainGoFlags() {
		return nil
	}
	env, ok := goenv.Key(dir, os.Environ())
	if !ok {
		return nil
	}
	c := &cleanListing{memo: m, tests: !p.noTests}
	if c.roots, c.files, err = listingRoots(p.modRoot, dir); err != nil {
		return nil
	}
	if slices.ContainsFunc(c.roots, func(root string) bool { return insideDir(root, m.dir) }) {
		return nil
	}
	s, inputs, state, err := c.scan()
	if err != nil {
		return nil
	}
	c.state, c.sums = state, s.sumFiles()
	c.key = cache.SumOf([]byte("listing"), m.run.Salt[:], []byte(env), []byte(dir), []byte(os.Getenv("PWD")), inputs[:],
		fmt.Appendf(nil, "%q %q %t %q", p.build.args(), patterns, p.noTests, c.roots))
	return c
}

func plainGoFlags() bool {
	file, err := os.ReadFile(filepath.Clean(goenv.File(os.Getenv("GOENV"))))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false
	}
	flags := os.Getenv("GOFLAGS") + " " + string(file)
	return !slices.ContainsFunc([]string{"-modfile", "-overlay", "GOWORK", "'", `"`}, func(s string) bool { return strings.Contains(flags, s) })
}

func (c *cleanListing) known() bool {
	if c == nil {
		return false
	}
	raw, ok := c.memo.store.Get(c.key)
	if !ok {
		return false
	}
	needed, embeds, ok := strings.Cut(string(raw), "\x00\x00")
	return ok && !slices.ContainsFunc(names(needed), unusable) && !slices.ContainsFunc(names(embeds), c.memo.risky)
}

func (c *cleanListing) remember(listed listing) {
	if c == nil || !listed.whole {
		return
	}
	needed := downloads(c.sums)
	for _, p := range listed.all {
		if p.Module != nil && p.Module.Dir != "" && !slices.Contains(c.roots, p.Module.Dir) {
			needed = append(needed, p.Module.Dir)
		}
	}
	slices.Sort(needed)
	var embeds []string
	for _, p := range localPackages(listed.all) {
		for _, f := range p.compiled(!c.tests) {
			if facts, ok := c.memo.facts(f); !ok || facts.marked {
				embeds = append(embeds, f)
			}
		}
	}
	s, _, state, err := c.scan()
	if err != nil || state != c.state || slices.ContainsFunc(s.dirs, func(dir string) bool { return cache.ChangedSince(dir, c.memo.start) }) {
		return
	}
	_ = c.memo.store.Put(c.key, []byte(strings.Join(slices.Compact(needed), "\x00")+"\x00\x00"+strings.Join(embeds, "\x00")))
}

func insideDir(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && filepath.IsLocal(rel)
}

func missing(path string) bool {
	_, err := os.Stat(path)
	return err != nil
}

func unusable(path string) bool {
	zip, isZip := strings.CutSuffix(path, ".ziphash")
	return missing(path) || isZip && !missing(zip+".partial")
}

func (s listingScan) sumFiles() []string {
	var out []string
	for _, in := range s.inputs {
		if strings.HasSuffix(in.path, ".sum") {
			out = append(out, in.path)
		}
	}
	return out
}

func downloads(sums []string) []string {
	root := filepath.Join(goenv.ModCache(os.Getenv), "cache", "download")
	var out []string
	for _, file := range sums {
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			continue
		}
		for line := range strings.Lines(string(data)) {
			f := strings.Fields(line)
			if len(f) != 3 {
				continue
			}
			version, isMod := strings.CutSuffix(f[1], "/go.mod")
			path, err := module.EscapePath(f[0])
			if err != nil {
				continue
			}
			if version, err = module.EscapeVersion(version); err != nil {
				continue
			}
			ext := ".ziphash"
			if isMod {
				ext = ".mod"
			}
			if at := filepath.Join(root, filepath.FromSlash(path), "@v", version+ext); !missing(at) {
				out = append(out, at)
			}
		}
	}
	return out
}

func names(list string) []string {
	if list == "" {
		return nil
	}
	return strings.Split(list, "\x00")
}

func listingRoots(modRoot, dir string) (roots, files []string, err error) {
	if modRoot == "" {
		return nil, nil, errNotTracked
	}
	main, err := filepath.Abs(modRoot)
	if err != nil {
		return nil, nil, err
	}
	mains := []string{main}
	roots = []string{main}
	if work := workFile(dir); work != "" {
		data, err := os.ReadFile(filepath.Clean(work))
		if err != nil {
			return nil, nil, err
		}
		f, err := modfile.ParseWork(work, data, nil)
		if err != nil {
			return nil, nil, err
		}
		at := filepath.Dir(work)
		mains = nil
		for _, u := range f.Use {
			mains = append(mains, under(at, u.Path))
		}
		roots = slices.Concat(roots, mains, localTargets(at, f.Replace))
		if _, err := os.Lstat(filepath.Join(at, "vendor")); err == nil {
			roots = append(roots, filepath.Join(at, "vendor"))
		}
		files = append(files, work)
		if _, err := os.Lstat(work + ".sum"); err == nil {
			files = append(files, work+".sum")
		}
	}
	for _, m := range mains {
		file := filepath.Join(m, "go.mod")
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			return nil, nil, err
		}
		f, err := modfile.Parse(file, data, nil)
		if err != nil {
			return nil, nil, err
		}
		roots = append(roots, localTargets(m, f.Replace)...)
	}
	slices.Sort(roots)
	return slices.Compact(roots), files, nil
}

func workFile(dir string) string {
	switch w := os.Getenv("GOWORK"); w {
	case "off":
		return ""
	case "":
	default:
		return w
	}
	for {
		file := filepath.Join(dir, "go.work")
		if fi, err := os.Stat(file); err == nil && !fi.IsDir() {
			return file
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

func under(dir, path string) string {
	if filepath.IsAbs(path) {
		return filepath.Clean(path)
	}
	return filepath.Join(dir, path)
}

func localTargets(dir string, replaces []*modfile.Replace) []string {
	var out []string
	for _, r := range replaces {
		if r.New.Version == "" {
			out = append(out, under(dir, r.New.Path))
		}
	}
	return out
}

type listingInput struct {
	path  string
	parse bool
}

type listingScan struct {
	roots  []string
	dirs   []string
	tree   []byte
	inputs []listingInput
}

func (c *cleanListing) scan() (s listingScan, inputs, state cache.Hash, err error) {
	s.roots = c.roots
	for _, f := range c.files {
		s.inputs = append(s.inputs, listingInput{path: f})
	}
	for _, root := range c.roots {
		if err := s.walk(root, root, true); err != nil {
			return s, inputs, state, err
		}
	}
	inputs, state, err = c.sum(s)
	return s, inputs, state, err
}

func (s *listingScan) walk(root, dir string, parse bool) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	s.dirs = append(s.dirs, dir)
	s.tree = append(append(s.tree, dir...), 0, 0)
	for _, d := range entries {
		name, kind := d.Name(), d.Type()
		if slices.Contains(versionStores, name) {
			continue
		}
		path := dir + string(filepath.Separator) + name
		s.tree = append(append(append(s.tree, name...), 0), fmt.Sprint(uint32(kind))...)
		s.tree = append(s.tree, 0)
		if kind.IsDir() {
			if slices.Contains(s.roots, path) {
				continue
			}
			listed := !slices.Contains(unlistedDirs, name) && !strings.HasPrefix(name, ".") && !strings.HasPrefix(name, "_")
			if err := s.walk(root, path, parse && listed); err != nil {
				return err
			}
			continue
		}
		if kind&fs.ModeSymlink != 0 {
			fi, err := os.Stat(path)
			if errors.Is(err, fs.ErrNotExist) {
				s.tree = append(s.tree, "gone"...)
				continue
			}
			if err != nil {
				return err
			}
			if fi.IsDir() {
				to, ok := s.insideRoots(path)
				if !ok {
					return errNotTracked
				}
				s.tree = append(append(s.tree, to...), 0)
				continue
			}
			kind = fi.Mode().Type()
			s.tree = append(s.tree, fmt.Sprint(uint32(kind))...)
		}
		if !kind.IsRegular() {
			continue
		}
		if goFile := strings.HasSuffix(name, ".go"); goFile || slices.Contains(moduleInputs, name) || slices.Contains(constrained, filepath.Ext(name)) {
			s.inputs = append(s.inputs, listingInput{path: path, parse: goFile && parse})
		}
	}
	return nil
}

func (s *listingScan) insideRoots(link string) (string, bool) {
	to, err := filepath.EvalSymlinks(link)
	if err != nil {
		return "", false
	}
	return to, slices.ContainsFunc(s.roots, func(root string) bool {
		root, err := filepath.EvalSymlinks(root)
		if err != nil {
			return false
		}
		rel, err := filepath.Rel(root, to)
		return err == nil && filepath.IsLocal(rel) && !slices.ContainsFunc(strings.Split(rel, string(filepath.Separator)), func(d string) bool { return slices.Contains(versionStores, d) })
	})
}

func (c *cleanListing) sum(s listingScan) (inputs, state cache.Hash, err error) {
	sums := make([][]byte, len(s.inputs))
	stamps := make([][]byte, len(s.inputs))
	errs := make([]error, len(s.inputs))
	next := make(chan int, len(s.inputs))
	for i := range s.inputs {
		next <- i
	}
	close(next)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for i := range next {
				in := s.inputs[i]
				fi, err := os.Stat(in.path)
				if err != nil || cache.ChangedSince(in.path, c.memo.start) {
					errs[i] = errNotTracked
					return
				}
				stamps[i] = fmt.Appendf(nil, "%d %d", fi.Size(), fi.ModTime().UnixNano())
				sums[i], errs[i] = c.memo.listedInput(in)
			}
		})
	}
	wg.Wait()
	inputs = cache.SumOf(append(sums, s.tree)...)
	return inputs, cache.SumOf(append(stamps, inputs[:])...), errors.Join(errs...)
}

func (m *parseMemo) listedInput(in listingInput) ([]byte, error) {
	if !in.parse {
		sum, err := m.run.FileSum(in.path)
		return sum[:], err
	}
	facts, ok := m.facts(in.path)
	if !ok {
		return nil, errNotTracked
	}
	return facts.listed[:], nil
}
