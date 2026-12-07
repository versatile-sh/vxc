package gocmd

import (
	"bytes"
	"context"
	"crypto/sha256"
	"debug/buildinfo"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/mod/modfile"

	"github.com/versatile-sh/vxc/kit/cache"
)

const memoSchema = "gocmd memo v3"

// Memo keeps the output of go commands in Files while nothing the command reads changed (docs/configuration.md, Cache).
// A nil Memo, or one without a clock, runs every command, and so does a command with an input the memo cannot follow.
type Memo struct {
	Files *cache.Files
	// EnvDir is where go env answers are kept, as MemoEnv keeps them.
	EnvDir string
	// Now is the clock.
	Now func() time.Time
	// Eager keeps an answer on its first miss; otherwise an answer is kept on the second miss of the same command, so a
	// one-off run does not pay for the manifest.
	Eager bool

	envs sync.Map
}

// Call is one go command.
type Call struct {
	Dir string
	// Environ is the environment the command runs under; nil runs it without the memo.
	Environ []string
	Args    []string
	// Content keys the output on the bytes of every file under the module roots, for a command that compiles or runs
	// cgo; otherwise on the names of the files and the header of each Go file.
	Content bool
	// Dirs are package directories the output depends on beyond the Dir of each package it lists.
	Dirs []string
}

type rootsRecord struct {
	Roots, Dirs, Fixed, Std []string
}

type plan struct {
	k1    cache.Hash
	env   Env
	roots []string
}

var errUntracked = errors.New("an input of the go command is not tracked")

// Output returns the kept output of c when nothing it depends on changed, or calls run and keeps what it returns.
func (m *Memo) Output(ctx context.Context, c Call, run func() ([]byte, error)) ([]byte, error) {
	if m == nil || m.Files == nil || m.Now == nil || c.Environ == nil {
		return run()
	}
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return run()
	}
	c.Dir = dir
	p, ok := m.plan(ctx, c)
	if !ok {
		return run()
	}
	if out, ok := m.lookup(p, c); ok {
		return out, nil
	}
	start := m.Now()
	out, err := run()
	if err != nil || bytes.Contains(out, []byte(`"Error"`)) || bytes.Contains(out, []byte(`"DepsErrors"`)) {
		return out, err
	}
	if !m.Eager && !m.seen(p.k1) {
		return out, nil
	}
	m.keep(ctx, p, c, start, out)
	return out, nil
}

func (m *Memo) seen(k1 cache.Hash) bool {
	mark := filepath.Join(m.EnvDir, "seen", hex.EncodeToString(k1[:]))
	if _, err := os.Stat(mark); err == nil {
		return true
	}
	if os.MkdirAll(filepath.Dir(mark), 0o750) == nil {
		_ = os.WriteFile(mark, nil, 0o600)
	}
	return false
}

func (m *Memo) lookup(p plan, c Call) ([]byte, bool) {
	raw, ok := m.Files.Get(p.k1)
	if !ok {
		return nil, false
	}
	var rec rootsRecord
	if json.Unmarshal(raw, &rec) != nil || len(rec.Roots) == 0 {
		return nil, false
	}
	for _, d := range slices.Concat(rec.Fixed, rec.Std) {
		if fi, err := os.Stat(d); err != nil || !fi.IsDir() {
			return nil, false
		}
	}
	k2, settled, err := m.manifest(p, rec, c, m.Now().Add(-cache.RacyWindow))
	if err != nil || !settled {
		return nil, false
	}
	if raw, ok = m.Files.Get(k2); !ok {
		return nil, false
	}
	return unpack(raw)
}

func (m *Memo) keep(ctx context.Context, p plan, c Call, start time.Time, out []byte) {
	listed, ok := scan(out)
	if !ok || listed.packages == 0 || listed.uncompiled && slices.Contains(c.Args, "-compiled") {
		return
	}
	rec := records(p, append(listed.dirs, c.Dirs...), listed.modules)
	if c.Content && !fixedTracked(rec.Fixed, p.env, contextOf(p.env, c.Args)) {
		return
	}
	k2, settled, err := m.manifest(p, rec, c, start.Add(-cache.RacyWindow))
	if err != nil || !settled {
		return
	}
	if again, ok := m.plan(ctx, c); !ok || again.k1 != p.k1 {
		return
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return
	}
	packed, err := pack(listed.built, out)
	if err == nil && m.Files.Put(k2, packed) == nil {
		_ = m.Files.Put(p.k1, raw)
	}
}

func (m *Memo) plan(ctx context.Context, c Call) (plan, bool) {
	settled := m.Now().Add(-cache.RacyWindow)
	es, ok := envSum(c.Dir, c.Environ, settled)
	if !ok || m.EnvDir == "" {
		return plan{}, false
	}
	env, ok := m.env(ctx, c, es, settled)
	if !ok || untracked(c, env) || !sameToolchain(env, c.Environ) {
		return plan{}, false
	}
	roots, ok := mainRoots(env)
	if !ok {
		return plan{}, false
	}
	var b bytes.Buffer
	write(&b, memoSchema, string(es[:]), c.Dir, strconv.FormatBool(c.Content), env.GOROOT)
	write(&b, strconv.Itoa(len(c.Args)))
	write(&b, c.Args...)
	if c.Content && env.CgoEnabled == "1" {
		ids, ok := compilerIDs(ctx, c, env)
		if !ok {
			return plan{}, false
		}
		write(&b, ids...)
	}
	for d := c.Dir; ; d = filepath.Dir(d) {
		for _, name := range moduleFiles {
			if data, err := os.ReadFile(filepath.Clean(filepath.Join(d, name))); err == nil {
				write(&b, filepath.Join(d, name), string(data))
			}
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	write(&b, roots...)
	return plan{k1: cache.Sum(b.Bytes()), env: env, roots: roots}, true
}

func (m *Memo) env(ctx context.Context, c Call, es [sha256.Size]byte, settled time.Time) (Env, bool) {
	if v, ok := m.envs.Load(es); ok {
		return v.(Env), true
	}
	env, err := memoEnv(ctx, m.EnvDir, c.Dir, c.Environ, es, settled, func(ctx context.Context, dir string) (Env, error) {
		return RunEnv(ctx, dir, c.Environ)
	})
	if err != nil {
		return Env{}, false
	}
	if again, ok := envSum(c.Dir, c.Environ, settled); ok && again == es {
		m.envs.Store(es, env)
	}
	return env, true
}

var moduleFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum", filepath.Join("vendor", "modules.txt")}

var (
	listFlags    = []string{"-e", "-deps", "-test", "-compiled", "-export", "-find", "-json"}
	listValues   = []string{"-json", "-tags", "-mod"}
	envFlags     = []string{"-trimpath", "-race", "-msan", "-asan", "-v"}
	envValues    = []string{"-tags", "-mod", "-buildvcs", "-count", "-p"}
	cgoFlagVars  = []string{"CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_FFLAGS", "CGO_LDFLAGS"}
	cgoPathVars  = []string{"CPATH", "C_INCLUDE_PATH", "CPLUS_INCLUDE_PATH", "OBJC_INCLUDE_PATH", "LIBRARY_PATH", "PKG_CONFIG_SYSROOT_DIR"}
	moduleModeOn = []string{"", "on", "auto"}
)

func untracked(c Call, env Env) bool {
	if env.GoMod == "" || env.GoMod == os.DevNull || env.GOROOT == "" || env.ModCache == "" {
		return true
	}
	if !slices.Contains(moduleModeOn, value(c.Environ, "GO111MODULE")) {
		return true
	}
	if env.GoWork != "" && env.GoWork != "off" && (filepath.Base(env.GoWork) != "go.work" || !within(c.Dir, filepath.Dir(env.GoWork))) {
		return true
	}
	if len(c.Args) == 0 || c.Args[0] != "list" || !knownFlags(c.Args[1:], listFlags, listValues) || !knownFlags(strings.Fields(env.GoFlags), envFlags, envValues) {
		return true
	}
	if slices.ContainsFunc(c.Args[1:], func(a string) bool { return outsidePattern(a, env) }) {
		return true
	}
	return c.Content && !cgoEnvTracked(c.Environ, env.GOROOT)
}

func value(environ []string, name string) string {
	var out string
	for _, kv := range environ {
		if v, ok := strings.CutPrefix(kv, name+"="); ok {
			out = v
		}
	}
	return out
}

func knownFlags(args, plain, valued []string) bool {
	for _, a := range args {
		if !strings.HasPrefix(a, "-") {
			continue
		}
		name, _, has := strings.Cut("-"+strings.TrimLeft(a, "-"), "=")
		if has && !slices.Contains(valued, name) || !has && !slices.Contains(plain, name) {
			return false
		}
	}
	return true
}

func outsidePattern(a string, env Env) bool {
	switch {
	case strings.HasPrefix(a, "-"):
		return false
	case a == "std" || a == "cmd":
		return true
	case !strings.Contains(a, "...") || strings.HasPrefix(a, "."):
		return false
	}
	return !filepath.IsAbs(a) || within(filepath.Clean(a), env.GOROOT) || within(filepath.Clean(a), env.ModCache)
}

func cgoEnvTracked(environ []string, goroot string) bool {
	for _, kv := range goEnvLines(environ, goroot) {
		k, v, _ := strings.Cut(kv, "=")
		if slices.Contains(cgoPathVars, k) && v != "" || slices.Contains(cgoFlagVars, k) && len(flagRefs(v)) > 0 {
			return false
		}
	}
	return true
}

func sameToolchain(env Env, environ []string) bool {
	want, err := os.Stat(filepath.Join(env.GOROOT, "bin", "go"))
	if err != nil || !goCommand(filepath.Join(env.GOROOT, "bin", "go"), want) {
		return false
	}
	named, err := lookIn(value(environ, "PATH"))
	if err != nil {
		return false
	}
	user, _ := os.ReadFile(filepath.Clean(goenvFile(value(environ, "GOENV"))))
	vars := map[string]string{"GOROOT": value(environ, "GOROOT")}
	if !sameDir(toolRoot(vars, string(user), named), env.GOROOT) {
		return false
	}
	started, err := exec.LookPath("go")
	if err != nil {
		return false
	}
	for _, p := range []string{named, started} {
		if fi, err := os.Stat(p); err != nil || !os.SameFile(want, fi) {
			return false
		}
	}
	return true
}

type commandCheck struct {
	info os.FileInfo
	ok   bool
}

var commandChecks sync.Map

func goCommand(path string, fi os.FileInfo) bool {
	if v, ok := commandChecks.Load(path); ok {
		if c := v.(commandCheck); os.SameFile(c.info, fi) && c.info.Size() == fi.Size() && c.info.ModTime().Equal(fi.ModTime()) {
			return c.ok
		}
	}
	info, err := buildinfo.ReadFile(path)
	ok := err == nil && info.Path == "cmd/go"
	commandChecks.Store(path, commandCheck{info: fi, ok: ok})
	return ok
}

func sameDir(a, b string) bool {
	ra, errA := filepath.EvalSymlinks(a)
	rb, errB := filepath.EvalSymlinks(b)
	return errA == nil && errB == nil && ra == rb
}

func mainRoots(env Env) ([]string, bool) {
	var mods, out []string
	seen := map[string]bool{}
	add := func(d string) {
		if d = filepath.Clean(d); !seen[d] {
			seen[d] = true
			out = append(out, d)
		}
	}
	local := func(base, p string) string {
		if filepath.IsAbs(p) {
			return p
		}
		return filepath.Join(base, p)
	}
	replaces := func(base string, rs []*modfile.Replace) {
		for _, r := range rs {
			if r.New.Version == "" {
				add(local(base, r.New.Path))
			}
		}
	}
	if env.GoWork != "" && env.GoWork != "off" {
		data, err := os.ReadFile(env.GoWork)
		if err != nil {
			return nil, false
		}
		wf, err := modfile.ParseWork(env.GoWork, data, nil)
		if err != nil {
			return nil, false
		}
		base := filepath.Dir(env.GoWork)
		for _, u := range wf.Use {
			mods = append(mods, local(base, u.Path))
		}
		replaces(base, wf.Replace)
	} else {
		mods = append(mods, filepath.Dir(env.GoMod))
	}
	for _, d := range mods {
		add(d)
		file := filepath.Join(d, "go.mod")
		data, err := os.ReadFile(filepath.Clean(file))
		if err != nil {
			return nil, false
		}
		mf, err := modfile.Parse(file, data, nil)
		if err != nil {
			return nil, false
		}
		replaces(d, mf.Replace)
	}
	slices.Sort(out)
	return out, len(out) > 0
}

func within(dir, base string) bool {
	return dir == base || strings.HasPrefix(dir, strings.TrimSuffix(base, string(filepath.Separator))+string(filepath.Separator))
}

type listedPackage struct {
	Dir             string
	ImportPath      string
	CompiledGoFiles []string
	Export          string
	Module          *struct{ Dir string }
}

type builtFile struct {
	Path string
	Size int64
}

type listing struct {
	packages      int
	uncompiled    bool
	dirs, modules []string
	built         []builtFile
}

func scan(out []byte) (listing, bool) {
	var l listing
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedPackage
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return l, true
		} else if err != nil {
			return listing{}, false
		}
		l.packages++
		if len(p.CompiledGoFiles) == 0 && !strings.HasSuffix(p.ImportPath, ".test") {
			l.uncompiled = true
		}
		if p.Dir != "" {
			l.dirs = append(l.dirs, p.Dir)
		}
		if p.Module != nil && p.Module.Dir != "" {
			l.modules = append(l.modules, p.Module.Dir)
		}
		for _, f := range p.CompiledGoFiles {
			if filepath.IsAbs(f) {
				l.built = append(l.built, builtFile{Path: f})
			}
		}
		if p.Export != "" {
			l.built = append(l.built, builtFile{Path: p.Export})
		}
	}
}

func records(p plan, dirs, modules []string) rootsRecord {
	roots, kept, fixed, std := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, r := range p.roots {
		roots[r] = true
	}
	rootOf := map[string]string{}
	for _, d := range slices.Concat(dirs, modules) {
		d = filepath.Clean(d)
		switch {
		case !filepath.IsAbs(d):
		case within(d, p.env.GOROOT):
			std[d] = true
		case within(d, p.env.ModCache):
			fixed[d] = true
		case !kept[d]:
			kept[d] = true
			roots[moduleRoot(d, rootOf)] = true
		}
	}
	if len(std) > 0 {
		for _, d := range []string{"src", filepath.Join("src", "vendor")} {
			if fi, err := os.Stat(filepath.Join(p.env.GOROOT, d)); err == nil && fi.IsDir() {
				std[filepath.Join(p.env.GOROOT, d)] = true
			}
		}
	}
	return rootsRecord{Roots: sorted(roots), Dirs: sorted(kept), Fixed: sorted(fixed), Std: sorted(std)}
}

func sorted(m map[string]bool) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

func moduleRoot(dir string, memo map[string]string) string {
	var walked []string
	root := dir
	for d := dir; ; d = filepath.Dir(d) {
		if r, ok := memo[d]; ok {
			root = r
			break
		}
		walked = append(walked, d)
		if _, err := os.Stat(filepath.Join(d, "go.mod")); err == nil {
			root = d
			break
		}
		if filepath.Dir(d) == d {
			root = dir
			break
		}
	}
	for _, d := range walked {
		memo[d] = root
	}
	return root
}

type entry struct {
	path string
	kind byte
	sum  cache.Key
	text string
}

const (
	kindName byte = 'n'
	kindSum  byte = 's'
	kindHead byte = 'h'
	kindDir  byte = 'd'
	kindLink byte = 'l'
)

type job struct {
	file string
	run  *cache.Run
}

type include struct {
	file  string
	lines []string
}

type walker struct {
	content, tests bool
	settled        time.Time
	isRoot, kept   map[string]bool
	realRoots      []string
	jobs           []job
	mu             sync.Mutex
	entries        []entry
	stale          bool
	visited, real  map[string]bool
	embeds         map[string]bool
	includes       []include
	fixedRun       *cache.Run
}

func (w *walker) add(e entry) {
	w.mu.Lock()
	w.entries = append(w.entries, e)
	w.mu.Unlock()
}

func (w *walker) dirSettled(path string) {
	if !cache.Settled(path, w.settled) {
		w.stale = true
	}
}

func (w *walker) whole(name string) bool {
	return w.content || slices.Contains(trackedFiles, name) || w.tests && strings.HasSuffix(name, "_test.go") ||
		slices.Contains(constrained, filepath.Ext(name))
}

var (
	trackedFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}
	constrained  = []string{".c", ".cc", ".cxx", ".cpp", ".m", ".s", ".S", ".sx", ".h", ".hh", ".hpp", ".hxx", ".f", ".F", ".for", ".f90", ".swig", ".swigcxx", ".syso"}
)

func (m *Memo) manifest(p plan, rec rootsRecord, c Call, settled time.Time) (cache.Hash, bool, error) {
	w := &walker{content: c.Content, settled: settled, isRoot: map[string]bool{}, kept: map[string]bool{}, visited: map[string]bool{}, real: map[string]bool{}, embeds: map[string]bool{},
		tests: slices.ContainsFunc(c.Args, func(a string) bool { return a == "-test" || strings.HasPrefix(a, "-test=") })}
	salt := listingSalt
	if c.Content {
		salt = ContentSalt
	}
	var runs []*cache.Run
	defer func() { closeRuns(runs) }()
	reals := make([]string, len(rec.Roots))
	for i, r := range rec.Roots {
		real, err := filepath.EvalSymlinks(r)
		if err != nil {
			return cache.Hash{}, false, err
		}
		reals[i], w.isRoot[r] = real, true
	}
	w.realRoots = slices.Concat(reals, immutable(p.env))
	for _, d := range rec.Dirs {
		w.kept[d] = true
	}
	for i, r := range rec.Roots {
		run := m.Files.Begin(r, salt)
		runs = append(runs, run)
		if err := w.walk(run, r, reals[i]); err != nil {
			return cache.Hash{}, false, err
		}
	}
	var loose *cache.Run
	for _, d := range rec.Dirs {
		if w.visited[d] {
			continue
		}
		if w.content {
			return cache.Hash{}, false, errUntracked
		}
		if loose == nil {
			loose = m.Files.Begin("loose "+rec.Roots[0], salt)
			runs = append(runs, loose)
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			return cache.Hash{}, false, err
		}
		w.collect(loose, d, "", entries)
	}
	if err := m.fixed(w, p, rec, c, salt, &runs); err != nil {
		return cache.Hash{}, false, err
	}
	if err := w.sum(); err != nil {
		return cache.Hash{}, false, err
	}
	if w.content && w.fixedRun != nil {
		if err := w.nested(w.fixedRun, slices.Concat(rec.Std, rec.Fixed)); err != nil {
			return cache.Hash{}, false, err
		}
		if err := w.sum(); err != nil {
			return cache.Hash{}, false, err
		}
	}
	if !w.content {
		if err := w.embedded(); err != nil {
			return cache.Hash{}, false, err
		}
	} else if !w.includesTracked(p.env, contextOf(p.env, c.Args)) {
		return cache.Hash{}, false, errUntracked
	}
	return w.key(p.k1), !w.stale, nil
}

func (m *Memo) fixed(w *walker, p plan, rec rootsRecord, c Call, salt cache.Hash, runs *[]*cache.Run) error {
	dirs := slices.Concat(rec.Std, rec.Fixed)
	if c.Content {
		tools, _ := filepath.Glob(filepath.Join(p.env.GOROOT, "pkg", "tool", "*", "*"))
		headers, _ := filepath.Glob(filepath.Join(p.env.GOROOT, "pkg", "include", "*"))
		for _, f := range slices.Concat(tools, headers) {
			key, ok := cache.StatKey(f, w.settled)
			if !ok {
				return errUntracked
			}
			w.add(entry{path: f, kind: kindName, text: string(key)})
		}
	}
	if len(dirs) == 0 {
		return nil
	}
	run := m.Files.Begin("gocmd fixed\x00"+c.Dir+"\x00"+strings.Join(c.Args, "\x00"), salt)
	*runs = append(*runs, run)
	for _, d := range dirs {
		if w.visited[d] {
			continue
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			return err
		}
		w.collect(run, d, "", entries)
	}
	w.fixedRun = run
	return nil
}

func (w *walker) nested(run *cache.Run, flat []string) error {
	for _, d := range sorted(w.embeds) {
		if !slices.Contains(flat, d) {
			continue
		}
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil || p == d || !e.IsDir() || w.visited[p] {
				return err
			}
			entries, err := os.ReadDir(p)
			if err != nil {
				return err
			}
			w.collect(run, p, "", entries)
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func immutable(env Env) []string {
	out := []string{env.GOROOT, env.ModCache}
	for _, d := range out[:2] {
		if real, err := filepath.EvalSymlinks(d); err == nil && real != d {
			out = append(out, real)
		}
	}
	return out
}

func (w *walker) walk(run *cache.Run, dir, real string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	w.collect(run, dir, real, entries)
	for _, d := range entries {
		name := d.Name()
		p := filepath.Join(dir, name)
		switch {
		case w.isRoot[p] || name == ".git":
		case d.IsDir():
			if !w.content && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "testdata") {
				continue
			}
			if err := w.walk(run, p, filepath.Join(real, name)); err != nil {
				return err
			}
		case w.content && isDir(p, d):
			target, err := filepath.EvalSymlinks(p)
			if err != nil || !w.covered(target) {
				return errUntracked
			}
		}
	}
	return nil
}

func (w *walker) covered(real string) bool {
	if slices.Contains(strings.Split(real, string(filepath.Separator)), ".git") {
		return false
	}
	return slices.ContainsFunc(w.realRoots, func(r string) bool { return within(real, r) })
}

func (w *walker) collect(run *cache.Run, dir, real string, entries []os.DirEntry) {
	w.visited[dir] = true
	if real != "" {
		w.real[real] = true
	}
	w.dirSettled(dir)
	w.add(entry{path: dir, kind: kindDir})
	for _, d := range entries {
		p := filepath.Join(dir, d.Name())
		if d.Type()&fs.ModeSymlink != 0 {
			target, _ := os.Readlink(p)
			w.add(entry{path: p, kind: kindLink, text: target})
		}
		switch {
		case isDir(p, d):
		case !regular(p, d):
			w.add(entry{path: p, kind: kindName, text: d.Type().String()})
		case strings.HasSuffix(p, ".go") || w.whole(d.Name()):
			w.jobs = append(w.jobs, job{p, run})
		default:
			w.add(entry{path: p, kind: kindName})
		}
	}
}

func (w *walker) sum() error {
	jobs := w.jobs
	w.jobs = nil
	errs := make([]error, len(jobs))
	next := make(chan int, len(jobs))
	for i := range jobs {
		next <- i
	}
	close(next)
	var wg sync.WaitGroup
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			fset := token.NewFileSet()
			for i := range next {
				j := jobs[i]
				s, p, err := FileSums(j.run, fset, j.file)
				if err != nil {
					errs[i] = err
					continue
				}
				dir := filepath.Dir(j.file)
				w.mu.Lock()
				if !p.Settled(w.settled) {
					w.stale = true
				}
				if s.Embeds {
					w.embeds[dir] = true
				}
				if len(s.Cgo) > 0 && w.kept[dir] {
					w.includes = append(w.includes, include{j.file, s.Cgo})
				}
				w.mu.Unlock()
				if w.whole(filepath.Base(j.file)) {
					w.add(entry{path: j.file, kind: kindSum, sum: s.Sum})
				} else {
					w.add(entry{path: j.file, kind: kindHead, sum: s.Head})
				}
			}
		})
	}
	wg.Wait()
	return errors.Join(errs...)
}

func (w *walker) embedded() error {
	for _, d := range sorted(w.embeds) {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			switch {
			case e.IsDir():
				w.dirSettled(p)
				w.add(entry{path: p, kind: kindDir})
			case e.Type()&fs.ModeSymlink != 0:
				target, _ := os.Readlink(p)
				w.add(entry{path: p, kind: kindLink, text: target})
			default:
				w.add(entry{path: p, kind: kindName, text: e.Type().String()})
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (w *walker) includesTracked(env Env, b buildContext) bool {
	fixed := immutable(env)
	for _, in := range w.includes {
		if !refsTracked(filepath.Dir(in.file), b.refs(filepath.Base(in.file), in.lines), w.real, fixed) {
			return false
		}
	}
	return true
}

func refsTracked(dir string, refs []string, walked map[string]bool, fixed []string) bool {
	for _, ref := range refs {
		if ref == "" || ref[0] != refPath {
			return false
		}
		p := strings.ReplaceAll(ref[1:], "${SRCDIR}", dir)
		if !filepath.IsAbs(p) {
			p = filepath.Join(dir, p)
		}
		if !pathTracked(filepath.Clean(p), walked, fixed) {
			return false
		}
	}
	return true
}

func pathTracked(p string, walked map[string]bool, fixed []string) bool {
	for {
		real, err := filepath.EvalSymlinks(p)
		if err == nil {
			if fi, err := os.Stat(real); err != nil {
				return false
			} else if !fi.IsDir() {
				real = filepath.Dir(real)
			}
			return walked[real] || slices.ContainsFunc(fixed, func(f string) bool { return within(real, f) })
		}
		if !errors.Is(err, fs.ErrNotExist) || filepath.Dir(p) == p {
			return false
		}
		p = filepath.Dir(p)
	}
}

func fixedTracked(dirs []string, env Env, b buildContext) bool {
	fixed := immutable(env)
	fset := token.NewFileSet()
	for _, d := range dirs {
		entries, err := os.ReadDir(d)
		if err != nil {
			return false
		}
		for _, e := range entries {
			if !e.Type().IsRegular() || !strings.HasSuffix(e.Name(), ".go") {
				continue
			}
			s, _, err := FileSums(nil, fset, filepath.Join(d, e.Name()))
			if err != nil || !refsTracked(d, b.refs(e.Name(), s.Cgo), nil, fixed) {
				return false
			}
		}
	}
	return true
}

func (w *walker) key(k1 cache.Hash) cache.Hash {
	slices.SortFunc(w.entries, func(a, b entry) int {
		if c := strings.Compare(a.path, b.path); c != 0 {
			return c
		}
		if c := int(a.kind) - int(b.kind); c != 0 {
			return c
		}
		return strings.Compare(a.text, b.text)
	})
	w.entries = slices.Compact(w.entries)
	var b bytes.Buffer
	b.Write(k1[:])
	var n [binary.MaxVarintLen64]byte
	for _, e := range w.entries {
		b.Write(n[:binary.PutUvarint(n[:], uint64(len(e.path)))])
		b.WriteString(e.path)
		b.WriteByte(e.kind)
		if e.kind == kindSum || e.kind == kindHead {
			b.Write(e.sum[:])
		}
		b.Write(n[:binary.PutUvarint(n[:], uint64(len(e.text)))])
		b.WriteString(e.text)
	}
	return cache.Sum(b.Bytes())
}

func isDir(p string, d os.DirEntry) bool {
	if d.IsDir() {
		return true
	}
	if d.Type()&fs.ModeSymlink == 0 {
		return false
	}
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

func regular(p string, d os.DirEntry) bool {
	switch {
	case d.Type().IsRegular():
		return true
	case d.Type()&fs.ModeSymlink == 0:
		return false
	}
	fi, err := os.Stat(p)
	return err == nil && fi.Mode().IsRegular()
}

func closeRuns(runs []*cache.Run) {
	for _, r := range runs {
		_ = r.Close()
	}
}

func pack(built []builtFile, out []byte) ([]byte, error) {
	for i, f := range built {
		fi, err := os.Stat(f.Path)
		if err != nil {
			return nil, err
		}
		built[i].Size = fi.Size()
	}
	head, err := json.Marshal(built)
	if err != nil {
		return nil, err
	}
	return append(append(head, '\n'), out...), nil
}

func unpack(raw []byte) ([]byte, bool) {
	head, out, ok := bytes.Cut(raw, []byte{'\n'})
	var built []builtFile
	if !ok || json.Unmarshal(head, &built) != nil {
		return nil, false
	}
	for _, f := range built {
		if fi, err := os.Stat(f.Path); err != nil || fi.Size() != f.Size {
			return nil, false
		}
	}
	return out, true
}
