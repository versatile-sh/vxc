package resultcache

import (
	"bytes"
	"crypto/sha256"
	"encoding"
	"errors"
	"fmt"
	"io"
	"maps"
	"math/bits"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/load"
	"github.com/versatile-sh/vxc/test/recovery"
)

// Sources keys a test binary by what goes into it, so a hit needs no build: the salt, standard packages by path,
// module cache ones by version, the others by their Go, C, assembly and embedded files, and with GoMod their go.mod.
type Sources struct {
	ModCache string
	Salt     []string
	LDFlags  string
	// CFlags are the words of CGO_CFLAGS and its like; one that begins with @ says that the compiler cannot be told from a key.
	CFlags []string
	GoMod  bool
	Files  *FileHashes
	// Now reads the time for the files memo when Files is nil.
	Now   func() time.Time
	files *FileHashes
	mods  sync.Map
}

const (
	hashWorkers = 8
	hashBuffer  = 64 << 10
)

var errFileChanged = errors.New("file changed while it was hashed")

// FileHashes remembers each package directory's hashed files for one run, so every Sources of the run reads them once.
// It must not outlive the run: it never notices a file changing.
type FileHashes struct {
	places sync.Map
	m      sync.Map
	mu     sync.Mutex
	notes  []cache.Mark
	now    func() time.Time
}

type fileDigest struct {
	once  sync.Once
	state []byte
	err   error
	files []string
	was   []cache.Mark
	own   cache.Mark
	embed []cache.Mark
	loose bool
}

// Note marks another file that goes into the keys of the run, before it is read.
func (f *FileHashes) Note(path string) {
	m := cache.MarkOf(path, f.now())
	f.mu.Lock()
	defer f.mu.Unlock()
	f.notes = append(f.notes, m)
}

// Moved returns those of pkgs whose files are no longer what the run hashed: a build that ran in between may have read
// other sources than its key says. When a noted file moved it returns them all. Each file is looked at once.
func (f *FileHashes) Moved(pkgs []*load.Package) []*load.Package {
	f.mu.Lock()
	notes := f.notes
	f.mu.Unlock()
	for _, n := range notes {
		if moved, unsure := n.Moved(); moved || unsure {
			return pkgs
		}
	}
	l := look{dirs: map[string]dirFiles{}, files: map[string]cache.Mark{}}
	var out []*load.Package
	for _, p := range pkgs {
		if v, ok := f.m.Load(digestKey(p)); ok && l.moved(p, v.(*fileDigest)) {
			out = append(out, p)
		}
	}
	return out
}

// OwnFoldersMoved reports whether a folder of pkgs that the go command lists got or lost an entry since the key was taken.
func (f *FileHashes) OwnFoldersMoved(pkgs []*load.Package) bool {
	for _, p := range pkgs {
		if v, ok := f.m.Load(digestKey(p)); ok && v.(*fileDigest).err == nil {
			if changed, _ := v.(*fileDigest).own.Moved(); changed {
				return true
			}
		}
	}
	return false
}

// FoldersMoved reports whether a folder of pkgs that the go command lists (own), or one an embed pattern lists (embed),
// got or lost an entry since the key was taken.
func (f *FileHashes) FoldersMoved(pkgs []*load.Package) (own, embed bool) {
	moved := func(m cache.Mark) bool {
		changed, _ := m.Moved()
		return changed
	}
	for _, p := range pkgs {
		if v, ok := f.m.Load(digestKey(p)); ok && v.(*fileDigest).err == nil {
			d := v.(*fileDigest)
			own, embed = own || moved(d.own), embed || slices.ContainsFunc(d.embed, moved)
		}
	}
	return own, embed
}

// ChangedSince returns those of pkgs with a source or a folder that changed at from or later: a build that began then may
// have read it before its key was taken.
func (f *FileHashes) ChangedSince(pkgs []*load.Package, from time.Time) []*load.Package {
	var out []*load.Package
	for _, p := range pkgs {
		v, ok := f.m.Load(digestKey(p))
		if !ok {
			continue
		}
		d := v.(*fileDigest)
		if slices.ContainsFunc(slices.Concat(d.was, d.embed, []cache.Mark{d.own}), func(m cache.Mark) bool { return cache.ChangedSince(m.Path(), from) }) {
			out = append(out, p)
		}
	}
	return out
}

func embedFolders(p *load.Package) []string {
	seen := map[string]bool{}
	for _, f := range slices.Concat(p.EmbedFiles, p.TestEmbedFiles, p.XTestEmbeds) {
		seen[p.Dir] = true
		for dir := path.Dir(f); dir != "." && dir != "/"; dir = path.Dir(dir) {
			top := filepath.Join(p.Dir, filepath.FromSlash(dir))
			if seen[top] {
				continue
			}
			_ = filepath.WalkDir(top, func(name string, e os.DirEntry, err error) error {
				if err == nil && e.IsDir() {
					seen[name] = true
				}
				return nil
			})
		}
	}
	return slices.Sorted(maps.Keys(seen))
}

type look struct {
	dirs  map[string]dirFiles
	files map[string]cache.Mark
	buf   []byte
}

type dirFiles struct {
	names []string
	err   error
}

func (l *look) moved(p *load.Package, d *fileDigest) bool {
	dir, ok := l.dirs[p.Dir]
	if !ok {
		dir.names, dir.err = sourceNames(p.Dir)
		l.dirs[p.Dir] = dir
	}
	if d.err != nil || dir.err != nil || !slices.Equal(inputFiles(p, dir.names), d.files) {
		return true
	}
	doubt := false
	for _, m := range d.was {
		now, ok := l.files[m.Path()]
		if !ok {
			now = cache.MarkOf(m.Path(), time.Time{})
			l.files[m.Path()] = now
		}
		moved, unsure := m.Since(now)
		if moved {
			return true
		}
		doubt = doubt || unsure
	}
	if !doubt {
		return false
	}
	if l.buf == nil {
		l.buf = make([]byte, hashBuffer)
	}
	state, err := digestState(p, d.files, l.buf)
	return err != nil || !bytes.Equal(state, d.state)
}

// NewFileHashes returns an empty memo for one run that reads the time from now.
func NewFileHashes(now func() time.Time) *FileHashes { return &FileHashes{now: now} }

func digestKey(p *load.Package) string {
	return strings.Join(slices.Concat([]string{p.ImportPath, p.Name, p.Dir}, p.GoFiles, []string{"|"}, p.CgoFiles, []string{"|"}, p.TestGoFiles, []string{"|"}, p.XTestGoFiles, []string{"|"}, p.EmbedFiles, []string{"|"}, p.TestEmbedFiles, []string{"|"}, p.XTestEmbeds), "\x00")
}

func (f *FileHashes) digest(p *load.Package, buf []byte) *fileDigest {
	v, _ := f.m.LoadOrStore(digestKey(p), &fileDigest{})
	d := v.(*fileDigest)
	d.once.Do(func() {
		var names []string
		if names, d.err = sourceNames(p.Dir); d.err != nil {
			return
		}
		d.files, d.loose = inputFiles(p, names), !goCountsAll(p, names)
		now := f.now()
		d.own = cache.MarkOf(p.Dir, now)
		for _, dir := range embedFolders(p) {
			d.embed = append(d.embed, cache.MarkOf(dir, now))
		}
		for _, name := range d.files {
			d.was = append(d.was, cache.MarkOf(filepath.Join(p.Dir, name), now))
		}
		if p.Module != nil && p.Module.Dir != "" {
			d.was = append(d.was, cache.MarkOf(filepath.Join(p.Module.Dir, "go.mod"), now))
		}
		d.state, d.err = digestState(p, d.files, buf)
	})
	return d
}

func digestState(p *load.Package, files []string, buf []byte) ([]byte, error) {
	h := sha256.New()
	fmt.Fprintf(h, "%s\n%s\n", p.ImportPath, p.Name)
	for _, f := range files {
		if err := hashFile(h, filepath.Join(p.Dir, f), filepath.ToSlash(f), buf); err != nil {
			return nil, err
		}
	}
	return h.(encoding.BinaryMarshaler).MarshalBinary()
}

// Keys returns the key of each test binary in pkgs by the import path it tests; one that links a cgo package a module
// version does not pin, or whose file cannot be read, gets none and is keyed by its bytes.
func (s *Sources) Keys(pkgs []*load.Package) map[string]cache.Key {
	keys, _ := s.KeysIn(pkgs)
	return keys
}

// KeysIn returns Keys, and the same keys with the directories the binary was built from: unless the build trims them, the
// compiler writes those into the binary, so a binary belongs to one checkout.
func (s *Sources) KeysIn(pkgs []*load.Package) (keys, placed map[string]cache.Key) {
	if s.files = s.Files; s.files == nil {
		s.files = NewFileHashes(s.Now)
	}
	s.mods.Clear()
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
	s.hashAll(all, hashes, bad)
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
	spoiled, ownC := make([]bool, len(all)), make([]bool, len(all))
	var build func(id int)
	build = func(id int) {
		if closure[id] != nil {
			return
		}
		closure[id] = make([]uint64, words)
		spoiled[id], ownC[id] = bad[id], s.ownC(all[id])
		for _, i := range all[id].Imported {
			j := ids[i]
			build(j)
			closure[id][rank[j]/64] |= 1 << (rank[j] % 64)
			for w, v := range closure[j] {
				closure[id][w] |= v
			}
			spoiled[id], ownC[id] = spoiled[id] || spoiled[j], ownC[id] || ownC[j]
		}
	}
	root := make([]int, len(all))
	var roots []string
	for id, p := range all {
		dir := s.root(p)
		if root[id] = slices.Index(roots, dir); dir != "" && root[id] < 0 {
			root[id], roots = len(roots), append(roots, dir)
		}
	}
	out, in := map[string]cache.Key{}, map[string]cache.Key{}
	head := append([]string{"vxtest-src-v3"}, s.Salt...)
	for _, p := range mains {
		tested, _ := strings.CutSuffix(p.ImportPath, ".test")
		set := make([]uint64, words)
		ok, placed := true, false
		for _, i := range p.Imported {
			j := ids[i]
			build(j)
			set[rank[j]/64] |= 1 << (rank[j] % 64)
			for w, v := range closure[j] {
				set[w] |= v
			}
			ok, placed = ok && !spoiled[j], placed || ownC[j]
		}
		if !ok {
			continue
		}
		parts := slices.Clone(head)
		linked := make([]bool, len(roots))
		for w, v := range set {
			for ; v != 0; v &= v - 1 {
				id := order[w*64+bits.TrailingZeros64(v)]
				parts = append(parts, hashes[id])
				if root[id] >= 0 {
					linked[root[id]] = true
				}
			}
		}
		out[tested] = sum(parts...)
		where := []string{"vxtest-placed-v1", out[tested].String()}
		for i, dir := range roots {
			if linked[i] {
				where = append(where, dir)
			}
		}
		slices.Sort(where[2:])
		in[tested] = sum(where...)
		if placed {
			out[tested] = in[tested]
		}
	}
	return out, in
}

func (s *Sources) root(p *load.Package) string {
	switch {
	case p.Standard:
		return ""
	case s.ModCache != "" && strings.HasPrefix(p.Dir, s.ModCache+string(filepath.Separator)):
		return s.ModCache
	case p.Module != nil && p.Module.Dir != "":
		return p.Module.Dir
	}
	return p.Dir
}

func (s *Sources) cgoSpoils(p *load.Package) bool {
	if !p.Cgo || p.Standard {
		return false
	}
	if linksLibrary(s.LDFlags) || linksSystemLibrary(p) {
		return true
	}
	return s.ownC(p) && (s.files == nil || s.files.digest(p, make([]byte, hashBuffer)).loose || s.reaches(p.Module.Dir))
}

func (s *Sources) pinned(p *load.Package) bool {
	return p.Module != nil && p.Module.Version != "" && s.ModCache != "" && strings.HasPrefix(p.Dir, s.ModCache+string(filepath.Separator))
}

func (s *Sources) ownC(p *load.Package) bool { return p.Cgo && !p.Standard && !s.pinned(p) }

func (s *Sources) reaches(module string) bool {
	words := append(strings.Fields(s.LDFlags), s.CFlags...)
	for i, w := range words {
		if strings.HasPrefix(w, "@") || strings.Contains(w, module) {
			return true
		}
		k := slices.IndexFunc(pathFlags, func(name string) bool { return strings.HasPrefix(w, name) })
		if k < 0 {
			continue
		}
		path := strings.TrimPrefix(w, pathFlags[k])
		if path == "" && i+1 < len(words) {
			path = words[i+1]
		}
		if !filepath.IsAbs(path) {
			return true
		}
	}
	return false
}

var libcLibraries = map[string]bool{"m": true, "dl": true, "pthread": true, "c": true}

func linksSystemLibrary(p *load.Package) bool {
	for _, name := range p.CgoFiles {
		data, err := os.ReadFile(filepath.Join(p.Dir, name))
		if err != nil {
			return true
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			_, directive, ok := strings.Cut(line, "#cgo")
			if !ok {
				continue
			}
			_, flags, _ := strings.Cut(directive, ":")
			if strings.Contains(directive, "pkg-config") || linksLibrary(flags) {
				return true
			}
		}
	}
	return false
}

func linksLibrary(flags string) bool {
	for _, f := range strings.Fields(flags) {
		if strings.HasPrefix(f, "-framework") {
			return true
		}
		parts := []string{f}
		if rest, ok := strings.CutPrefix(f, "-Wl,"); ok {
			parts = strings.Split(rest, ",")
		}
		for _, part := range parts {
			if lib, ok := strings.CutPrefix(part, "-l"); ok && !libcLibraries[lib] {
				return true
			}
			if filepath.IsAbs(part) && (strings.Contains(part, ".so") || strings.HasSuffix(part, ".a") || strings.HasSuffix(part, ".dylib")) {
				return true
			}
		}
	}
	return false
}

func (s *Sources) hashAll(all []*load.Package, hashes []string, bad []bool) {
	next := make(chan int)
	var wg recovery.Group
	for range min(hashWorkers, runtime.GOMAXPROCS(0), max(len(all), 1)) {
		wg.Spawn(func() {
			buf := make([]byte, hashBuffer)
			for i := range next {
				func() {
					defer wg.Catch()
					bad[i] = true
					h, err := s.pkgHash(all[i], buf)
					hashes[i] = string(h)
					bad[i] = err != nil || all[i].Err != nil || s.cgoSpoils(all[i])
				}()
			}
		})
	}
	for i := range all {
		next <- i
	}
	close(next)
	wg.Wait()
}

func (s *Sources) pkgHash(p *load.Package, buf []byte) ([]byte, error) {
	switch {
	case p.Standard:
		h := sha256.New()
		fmt.Fprintf(h, "%s\n%s\n", p.ImportPath, p.Name)
		return h.Sum(nil), nil
	case s.pinned(p):
		h := sha256.New()
		fmt.Fprintf(h, "%s\n%s\n", p.ImportPath, p.Name)
		fmt.Fprintf(h, "module %s@%s\n", p.Module.Path, p.Module.Version)
		return h.Sum(nil), nil
	}
	d := s.files.digest(p, buf)
	h := sha256.New()
	if d.err != nil {
		fmt.Fprintf(h, "%s\n%s\n", p.ImportPath, p.Name)
		return h.Sum(nil), d.err
	}
	if err := h.(encoding.BinaryUnmarshaler).UnmarshalBinary(d.state); err != nil {
		return nil, err
	}
	var err error
	if s.GoMod && p.Module != nil && p.Module.Dir != "" {
		err = s.hashGoMod(h, p.Module.Dir)
	}
	return h.Sum(nil), err
}

func (s *Sources) hashGoMod(h io.Writer, dir string) error {
	read, _ := s.mods.LoadOrStore(dir, sync.OnceValues(func() (string, error) {
		raw, err := os.ReadFile(filepath.Join(dir, "go.mod"))
		if err != nil {
			return "", err
		}
		return canonicalMod(raw), nil
	}))
	c, err := read.(func() (string, error))()
	if err != nil {
		return err
	}
	fmt.Fprintf(h, "go.mod %d\n", len(c))
	_, err = io.WriteString(h, c)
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

func regular(dir string, e os.DirEntry) bool {
	if e.Type()&os.ModeSymlink == 0 {
		return e.Type().IsRegular()
	}
	info, err := os.Stat(filepath.Join(dir, e.Name()))
	return err == nil && info.Mode().IsRegular()
}

func sourceNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if ext := filepath.Ext(e.Name()); (buildInputs[ext] || ext == ".go") && regular(dir, e) {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func underTest(p *load.Package) bool {
	path, _, _ := strings.Cut(p.ImportPath, " [")
	return p.ForTest != "" && (path == p.ForTest || path == p.ForTest+"_test")
}

func inputFiles(p *load.Package, names []string) []string {
	embeds := p.EmbedFiles
	files := slices.Concat(p.GoFiles, p.CgoFiles)
	if underTest(p) || len(p.TestGoFiles)+len(p.XTestGoFiles) == 0 {
		files = slices.Concat(files, p.TestGoFiles, p.XTestGoFiles, names)
		embeds = slices.Concat(embeds, p.TestEmbedFiles, p.XTestEmbeds)
	} else {
		files = append(files, slices.DeleteFunc(slices.Clone(names), func(f string) bool { return strings.HasSuffix(f, "_test.go") })...)
	}
	for _, f := range embeds {
		files = append(files, filepath.FromSlash(f))
	}
	slices.Sort(files)
	return slices.Compact(files)
}

func hashFile(h io.Writer, path, name string, buf []byte) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	if _, err := io.WriteString(h, "file "+name+" "+strconv.FormatInt(info.Size(), 10)+"\n"); err != nil {
		return err
	}
	n, err := io.CopyBuffer(h, io.LimitReader(file, info.Size()), buf)
	if err != nil {
		return err
	}
	if n != info.Size() {
		return errFileChanged
	}
	return nil
}
