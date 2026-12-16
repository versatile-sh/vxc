package app

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/test/build"
)

const (
	keptVersions = 4
	keptBytes    = 4 << 30
	recentFor    = time.Hour
	idleFor      = 24 * time.Hour
	markFor      = 30 * 24 * time.Hour
	walkAgain    = 24 * time.Hour
	walkFull     = 10 * time.Minute
	walkLines    = 4096
	firstCredit  = 1 << 20
	largeCredit  = 64 << 20
	trimMark     = ".trimmed"
)

type walkRecord struct {
	at           time.Time
	found, since int64
	lines        int
	file         os.FileInfo
}

func readWalk(mark string) (walkRecord, bool) {
	f, err := os.Open(filepath.Clean(mark))
	if err != nil {
		return walkRecord{}, false
	}
	defer f.Close()
	var w walkRecord
	if w.file, err = f.Stat(); err != nil {
		return walkRecord{}, false
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		return w, false
	}
	lines := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	w.lines = len(lines)
	var at int64
	if _, err := fmt.Sscanf(lines[0], "%d %d", &at, &w.found); err != nil {
		return w, false
	}
	w.at = time.Unix(at, 0)
	for _, line := range lines[1:] {
		n, err := strconv.ParseInt(line, 10, 64)
		if err != nil || n < 0 {
			return w, false
		}
		w.since += n
	}
	return w, true
}

func (w walkRecord) passed(limit int64) bool {
	if w.found > limit {
		return w.since > limit || time.Since(w.at) >= walkFull
	}
	return w.found+w.since > limit
}

func (w walkRecord) due(limit int64) bool {
	age := time.Since(w.at)
	return age < -time.Minute || age >= walkAgain || w.lines >= walkLines || w.passed(limit)
}

type room struct {
	b            binaries
	limit        int64
	mu           sync.Mutex
	used         bool
	credit, next int64
	noted        os.FileInfo
	stored       int64
	elsewhere    func() int64
}

func (r *room) left() int64 {
	if r.elsewhere == nil {
		return r.limit
	}
	return r.limit - r.elsewhere()
}

func (b binaries) room(limit int64) *room {
	if b == "" {
		return nil
	}
	return &room{b: b, limit: limit, next: firstCredit}
}

func (r *room) begin() {
	if r.used || os.MkdirAll(string(r.b), 0o750) != nil {
		return
	}
	r.used = true
	left := r.left()
	if w, ok := readWalk(r.b.mark()); !ok || w.passed(left) {
		r.b.walk(left, w)
	}
}

func (r *room) end() {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.used {
		return
	}
	r.b.trimNow(r.left())
}

func (r *room) reserve(n int64) bool {
	if r == nil {
		return true
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.stored+n > r.left() {
		return false
	}
	r.stored += n
	return true
}

func (r *room) add(n int64) {
	if r == nil || n <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.stored += n
	r.announce(n)
}

func (r *room) addReserved(n int64) {
	if r == nil || n <= 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.announce(n)
}

func (r *room) announce(n int64) {
	r.begin()
	if !r.stands() {
		r.credit = 0
	}
	if n > r.credit {
		more := max(n-r.credit, r.next)
		r.b.note(strconv.FormatInt(more, 10))
		r.credit, r.next = r.credit+more, min(2*r.next, largeCredit)
		r.noted, _ = os.Stat(r.b.mark())
	}
	r.credit -= n
}

func (r *room) stands() bool {
	now, err := os.Stat(r.b.mark())
	return err == nil && r.noted != nil && os.SameFile(now, r.noted) && now.Size() >= r.noted.Size()
}

func (b binaries) mark() string { return filepath.Join(string(b), trimMark) }

func (b binaries) note(line string) {
	if b != "" {
		_ = appendLine(b.mark(), line)
	}
}

func (b binaries) trimNow(limit int64) {
	if b == "" {
		return
	}
	w, ok := readWalk(b.mark())
	if !ok || w.due(limit) {
		b.walk(limit, w)
		return
	}
	phase("-", "walk_spared")
}

func (b binaries) walk(limit int64, before walkRecord) {
	if total, err := b.trim(limit, limit/4*3); err == nil {
		b.walked(b.mark(), before, total)
	}
}

func (b binaries) walked(mark string, before walkRecord, total int64) {
	if now, err := os.Stat(mark); err == nil && (before.file == nil || !os.SameFile(now, before.file) || now.Size() < before.file.Size()) {
		return
	}
	tmp, err := os.CreateTemp(string(b), trimMark+"-")
	if err != nil {
		return
	}
	head := fmt.Sprintf("%d %d\n", time.Now().Unix(), total)
	if raw, err := os.ReadFile(filepath.Clean(mark)); err == nil {
		if lines := strings.SplitAfter(string(raw), "\n"); len(lines) > before.lines {
			head += strings.Join(lines[before.lines:], "")
		}
	}
	_, werr := tmp.WriteString(head)
	if cerr := tmp.Close(); werr != nil || cerr != nil || os.Rename(tmp.Name(), mark) != nil {
		_ = os.Remove(tmp.Name())
	}
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(filepath.Clean(path), os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(line + "\n")
	return errors.Join(err, f.Close())
}

func (b binaries) trim(limit, target int64) (int64, error) {
	if b == "" {
		return 0, nil
	}
	pkgs, err := os.ReadDir(string(b))
	if err != nil {
		return 0, err
	}
	type old struct {
		dir string
		version
	}
	shared, err := sharedEntries(string(b))
	if err != nil {
		return 0, err
	}
	use := diskUse{names: map[fileID]int{}}
	for _, f := range shared {
		use.add(f.files)
	}
	var evictable, newest []old
	for _, p := range pkgs {
		if !p.IsDir() || strings.HasPrefix(p.Name(), ".") {
			continue
		}
		dir := filepath.Join(string(b), p.Name())
		dropLoneMarks(dir)
		for i, v := range versions(dir, "") {
			use.add(v.files)
			if i > 0 {
				evictable = append(evictable, old{dir, v})
			} else {
				newest = append(newest, old{dir, v})
			}
		}
	}
	if use.total <= limit {
		return use.total, nil
	}
	var idle, linked, compiled []evictee
	sorted := func(e evictee, then *[]evictee) {
		switch age := time.Since(e.used); {
		case age >= idleFor:
			idle = append(idle, e)
		case age >= recentFor:
			*then = append(*then, e)
		}
	}
	for _, e := range evictable {
		sorted(evictee{e.used, e.files, func() { drop(e.dir, e.name) }}, &idle)
	}
	for _, e := range newest {
		sorted(evictee{e.used, e.files, func() { drop(e.dir, e.name) }}, &linked)
	}
	for _, f := range shared {
		sorted(evictee{f.used, f.files, func() { evictFile(f.path) }}, &compiled)
	}
	for _, some := range [][]evictee{idle, linked, compiled} {
		slices.SortFunc(some, func(x, y evictee) int { return x.used.Compare(y.used) })
		for _, e := range some {
			if use.total <= target {
				return use.total, nil
			}
			e.evict()
			use.drop(e.files)
		}
	}
	return use.total, nil
}

type evictee struct {
	used  time.Time
	files []os.FileInfo
	evict func()
}

type sharedFile struct {
	path string
	version
}

func sharedEntries(bin string) ([]sharedFile, error) {
	root := filepath.Dir(bin)
	if filepath.Base(root) != "vxtest" {
		return nil, nil
	}
	out, err := regularFiles(filepath.Join(root, "vet"))
	if err != nil {
		return nil, err
	}
	slots, err := os.ReadDir(filepath.Join(root, "obj"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	sets, err := build.ArchiveSets(filepath.Join(root, "obj"))
	if err != nil {
		return nil, err
	}
	for _, s := range sets {
		out = append(out, sharedFile{s.Dir, version{name: filepath.Base(s.Dir), used: s.Used, files: s.Files}})
	}
	for _, sl := range slots {
		if !sl.IsDir() {
			continue
		}
		files, err := regularFiles(filepath.Join(root, "obj", sl.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, files...)
	}
	return out, nil
}

func regularFiles(dir string) ([]sharedFile, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	var out []sharedFile
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || e.Name() == "trim.txt" {
			continue
		}
		info, err := e.Info()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if info.Mode().IsRegular() {
			out = append(out, sharedFile{filepath.Join(dir, e.Name()), version{e.Name(), info.ModTime(), []os.FileInfo{info}}})
		}
	}
	return out, nil
}

func evictFile(path string) {
	gone := filepath.Join(filepath.Dir(path), ".evict-"+strconv.FormatInt(time.Now().UnixNano(), 36)+"-"+filepath.Base(path))
	if os.Rename(path, gone) == nil {
		_ = os.RemoveAll(gone)
	}
}

type version struct {
	name  string
	used  time.Time
	files []os.FileInfo
}

type diskUse struct {
	total int64
	names map[fileID]int
}

func (d *diskUse) add(files []os.FileInfo) {
	for _, f := range files {
		id, ok := idOf(f)
		if !ok || d.names[id] == 0 {
			d.total += f.Size()
		}
		if ok {
			d.names[id]++
		}
	}
}

func (d *diskUse) drop(files []os.FileInfo) {
	for _, f := range files {
		id, ok := idOf(f)
		if ok {
			d.names[id]--
		}
		if !ok || d.names[id] == 0 {
			d.total -= f.Size()
		}
	}
}

func dropLoneMarks(dir string) {
	marks, err := filepath.Glob(filepath.Join(dir, "*"+inertSuffix))
	if err != nil {
		return
	}
	for _, m := range marks {
		if info, err := os.Stat(m); err == nil && time.Since(info.ModTime()) >= markFor && !fileExists(strings.TrimSuffix(m, inertSuffix)) {
			_ = os.Remove(m)
		}
	}
}

func versions(dir, newest string) []version {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var vs []version
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, ".") || strings.HasSuffix(n, inertSuffix) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		vs = append(vs, version{n, info.ModTime(), []os.FileInfo{info}})
	}
	slices.SortFunc(vs, func(x, y version) int {
		switch {
		case x.name == newest:
			return -1
		case y.name == newest:
			return 1
		}
		return cmp.Or(y.used.Compare(x.used), strings.Compare(x.name, y.name))
	})
	return vs
}

func drop(dir, name string) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return
	}
	defer root.Close()
	_ = root.Remove(name)
	_ = root.Remove(name + inertSuffix)
}

func touch(path string) {
	now := time.Now()
	_ = os.Chtimes(path, now, now)
}
