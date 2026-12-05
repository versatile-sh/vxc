package gocmd

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

const memoSchema = "gocmd memo v1"

// Memo keeps the output of go commands in Files while nothing the command reads changed (docs/configuration.md, Cache).
// A nil Memo, or one without a clock, runs every command.
type Memo struct {
	Files *cache.Files
	// EnvDir is where go env answers are kept, as MemoEnv keeps them.
	EnvDir string
	// Now is the clock.
	Now func() time.Time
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
	Roots, Dirs []string
}

// Output returns the kept output of c when nothing it depends on changed, or calls run and keeps what it returns.
func (m *Memo) Output(ctx context.Context, c Call, run func() ([]byte, error)) ([]byte, error) {
	if m == nil || m.Files == nil || m.Now == nil || c.Environ == nil {
		return run()
	}
	environ := c.Environ
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return run()
	}
	k1, ok := m.rootsKey(dir, environ, c)
	if !ok {
		return run()
	}
	env, err := MemoEnv(ctx, m.EnvDir, dir, environ, func(ctx context.Context, dir string) (Env, error) { return RunEnv(ctx, dir, environ) })
	if err != nil {
		return run()
	}
	if raw, ok := m.Files.Get(k1); ok {
		var rec rootsRecord
		if json.Unmarshal(raw, &rec) == nil {
			if k2, _, err := m.manifest(k1, rec, c.Content, time.Time{}); err == nil {
				if raw, ok := m.Files.Get(k2); ok {
					if out, ok := unpack(raw); ok {
						return out, nil
					}
				}
			}
		}
	}
	start := m.Now()
	out, err := run()
	if err != nil || bytes.Contains(out, []byte(`"Error"`)) || bytes.Contains(out, []byte(`"DepsErrors"`)) {
		return out, err
	}
	m.keep(k1, dir, environ, c, env, start, out)
	return out, nil
}

func (m *Memo) keep(k1 cache.Hash, dir string, environ []string, c Call, env Env, start time.Time, out []byte) {
	listed, built, ok := scan(out)
	if !ok {
		return
	}
	rec := records(env, append(listed, c.Dirs...))
	k2, settled, err := m.manifest(k1, rec, c.Content, start.Add(-cache.RacyWindow))
	if err != nil || !settled {
		return
	}
	if again, ok := m.rootsKey(dir, environ, c); !ok || again != k1 {
		return
	}
	raw, err := json.Marshal(rec)
	if err != nil {
		return
	}
	packed, err := pack(built, out)
	if err == nil && m.Files.Put(k2, packed) == nil {
		_ = m.Files.Put(k1, raw)
	}
}

func (m *Memo) rootsKey(dir string, environ []string, c Call) (cache.Hash, bool) {
	es, ok := envSum(dir, environ)
	if !ok {
		return cache.Hash{}, false
	}
	var b bytes.Buffer
	write(&b, memoSchema, string(es[:]), dir, strconv.FormatBool(c.Content))
	write(&b, strconv.Itoa(len(c.Args)))
	write(&b, c.Args...)
	for d := dir; ; d = filepath.Dir(d) {
		for _, name := range moduleFiles {
			if data, err := os.ReadFile(filepath.Clean(filepath.Join(d, name))); err == nil {
				write(&b, filepath.Join(d, name), string(data))
			}
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	return cache.Sum(b.Bytes()), true
}

var moduleFiles = []string{"go.sum", "go.work.sum", filepath.Join("vendor", "modules.txt")}

type listedDirs struct {
	Dir             string
	CompiledGoFiles []string
	Export          string
}

func scan(out []byte) (dirs, built []string, ok bool) {
	dec := json.NewDecoder(bytes.NewReader(out))
	for {
		var p listedDirs
		if err := dec.Decode(&p); errors.Is(err, io.EOF) {
			return dirs, built, true
		} else if err != nil {
			return nil, nil, false
		}
		if p.Dir != "" {
			dirs = append(dirs, p.Dir)
		}
		for _, f := range p.CompiledGoFiles {
			if filepath.IsAbs(f) {
				built = append(built, f)
			}
		}
		if p.Export != "" {
			built = append(built, p.Export)
		}
	}
}

func records(env Env, dirs []string) rootsRecord {
	immutable := func(d string) bool {
		for _, base := range []string{env.GOROOT, env.ModCache} {
			if base != "" && (d == base || strings.HasPrefix(d, base+string(filepath.Separator))) {
				return true
			}
		}
		return false
	}
	roots, kept := map[string]bool{}, map[string]bool{}
	rootOf := map[string]string{}
	for _, d := range dirs {
		d = filepath.Clean(d)
		if !filepath.IsAbs(d) || immutable(d) || kept[d] {
			continue
		}
		kept[d] = true
		roots[moduleRoot(d, rootOf)] = true
	}
	return rootsRecord{Roots: slices.Sorted(mapsKeys(roots)), Dirs: slices.Sorted(mapsKeys(kept))}
}

func mapsKeys(m map[string]bool) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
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
}

const (
	kindName byte = 'n'
	kindSum  byte = 's'
	kindHead byte = 'h'
	kindDir  byte = 'd'
)

type walker struct {
	content bool
	settled time.Time
	mu      sync.Mutex
	entries []entry
	stale   bool
	visited map[string]bool
	embeds  map[string]bool
}

func (w *walker) add(e entry) {
	w.mu.Lock()
	w.entries = append(w.entries, e)
	w.mu.Unlock()
}

func (w *walker) dirSettled(path string) {
	if !w.settled.IsZero() && !cache.Settled(path, w.settled) {
		w.stale = true
	}
}

func (m *Memo) manifest(k1 cache.Hash, rec rootsRecord, content bool, settled time.Time) (cache.Hash, bool, error) {
	w := &walker{content: content, settled: settled, visited: map[string]bool{}, embeds: map[string]bool{}}
	salt := ManifestSalt
	if content {
		salt = ContentSalt
	}
	type job struct {
		file string
		run  *cache.Run
	}
	var jobs []job
	var runs []*cache.Run
	isRoot := map[string]bool{}
	for _, r := range rec.Roots {
		isRoot[r] = true
	}
	collect := func(run *cache.Run, dir string, entries []os.DirEntry) {
		w.visited[dir] = true
		w.dirSettled(dir)
		w.add(entry{path: dir, kind: kindDir})
		for _, d := range entries {
			if d.IsDir() {
				continue
			}
			p := filepath.Join(dir, d.Name())
			if !regular(p, d) {
				w.add(entry{path: p, kind: kindName})
				continue
			}
			if w.content || strings.HasSuffix(p, ".go") || slices.Contains(trackedFiles, d.Name()) {
				jobs = append(jobs, job{p, run})
				continue
			}
			w.add(entry{path: p, kind: kindName})
		}
	}
	for _, r := range rec.Roots {
		run := m.Files.Begin(r, salt)
		runs = append(runs, run)
		var walk func(dir string) error
		walk = func(dir string) error {
			entries, err := os.ReadDir(dir)
			if err != nil {
				return err
			}
			collect(run, dir, entries)
			for _, d := range entries {
				name := d.Name()
				p := filepath.Join(dir, name)
				if !d.IsDir() || strings.HasPrefix(name, ".") || !w.content && (name == "testdata" || strings.HasPrefix(name, "_")) || isRoot[p] {
					continue
				}
				if err := walk(p); err != nil {
					return err
				}
			}
			return nil
		}
		if err := walk(r); err != nil {
			closeRuns(runs)
			return cache.Hash{}, false, err
		}
	}
	var loose *cache.Run
	for _, d := range rec.Dirs {
		if w.visited[d] {
			continue
		}
		if loose == nil {
			loose = m.Files.Begin(d, salt)
			runs = append(runs, loose)
		}
		entries, err := os.ReadDir(d)
		if err != nil {
			closeRuns(runs)
			return cache.Hash{}, false, err
		}
		collect(loose, d, entries)
	}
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
				if !settled.IsZero() && !p.Settled(settled) {
					w.mu.Lock()
					w.stale = true
					w.mu.Unlock()
				}
				switch {
				case w.content || slices.Contains(trackedFiles, filepath.Base(j.file)):
					w.add(entry{path: j.file, kind: kindSum, sum: s.Sum})
				default:
					w.add(entry{path: j.file, kind: kindHead, sum: s.Head})
				}
				if s.Embeds {
					w.mu.Lock()
					w.embeds[filepath.Dir(j.file)] = true
					w.mu.Unlock()
				}
			}
		})
	}
	wg.Wait()
	closeRuns(runs)
	if err := errors.Join(errs...); err != nil {
		return cache.Hash{}, false, err
	}
	for _, d := range slices.Sorted(mapsKeys(w.embeds)) {
		err := filepath.WalkDir(d, func(p string, e fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if e.IsDir() {
				w.dirSettled(p)
			}
			w.add(entry{path: p, kind: kindName})
			return nil
		})
		if err != nil {
			return cache.Hash{}, false, err
		}
	}
	slices.SortFunc(w.entries, func(a, b entry) int {
		if c := strings.Compare(a.path, b.path); c != 0 {
			return c
		}
		return int(a.kind) - int(b.kind)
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
	}
	return cache.Sum(b.Bytes()), !w.stale, nil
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

var trackedFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum", "modules.txt"}

func closeRuns(runs []*cache.Run) {
	for _, r := range runs {
		_ = r.Close()
	}
}

func pack(built []string, out []byte) ([]byte, error) {
	head, err := json.Marshal(built)
	if err != nil {
		return nil, err
	}
	return append(append(head, '\n'), out...), nil
}

func unpack(raw []byte) ([]byte, bool) {
	head, out, ok := bytes.Cut(raw, []byte{'\n'})
	var built []string
	if !ok || json.Unmarshal(head, &built) != nil {
		return nil, false
	}
	for _, f := range built {
		if _, err := os.Stat(f); err != nil {
			return nil, false
		}
	}
	return out, true
}
