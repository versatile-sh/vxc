package resultcache

import (
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
)

const startEntries = 4096

// Start is the moment a test began, with the names that its package directory, the testdata below it, the repository root
// and .git, where git makes and removes its lock, held then, and the state of the paths it was told to hold.
type Start struct {
	at   time.Time
	dirs map[string]map[string]bool
	held map[string]string
	own  map[string]bool
	end  time.Time
}

const endSlack = 25 * time.Millisecond

// Wrote returns b for a run that ended at end and is known to have written the paths, itself or a program it started. It
// excuses them only where a started program looked: go test does not see that either, and replays the result.
func (b Start) Wrote(paths []string, end time.Time) Start {
	b.own, b.end = map[string]bool{}, end
	for _, p := range paths {
		for ; p != "." && p != "/" && !b.own[p]; p = path.Dir(p) {
			b.own[p] = true
		}
	}
	return b
}

const (
	maxHeld  = 256
	maxState = 32 << 20
)

// Holding returns b with the state the named paths are in now, before the test runs: a path a test writes in every run and
// leaves as it found it has not changed, though its times have.
func (s Results) Holding(b Start, names []string) Start {
	b.held = map[string]string{}
	if len(names) > maxHeld {
		return b
	}
	for _, name := range names {
		if v, ok := s.state(name); ok {
			b.held[name] = v
		}
	}
	return b
}

func (s Results) asFound(name string, start Start) bool {
	was, ok := start.held[name]
	if !ok {
		return false
	}
	is, ok := s.state(name)
	return ok && is == was
}

func (s Results) state(name string) (string, bool) {
	p := filepath.Join(s.Root, filepath.FromSlash(name))
	info, err := os.Stat(p)
	switch {
	case absent(err):
		return "missing", true
	case err != nil:
		return "", false
	case info.IsDir():
		entries, err := os.ReadDir(p)
		if err != nil {
			return "", false
		}
		parts := []string{info.Mode().String()}
		for _, e := range entries {
			size := int64(0)
			if i, err := e.Info(); err == nil && i.Mode().IsRegular() {
				size = i.Size()
			}
			parts = append(parts, e.Name(), e.Type().String(), strconv.FormatInt(size, 10))
		}
		return sum(parts...).String(), true
	case !info.Mode().IsRegular() || info.Size() > maxState:
		return "", false
	}
	v, err := s.hashInput(Input{Op: "open", Name: name})
	return info.Mode().String() + " " + v, err == nil
}

// Rewritten returns the paths whose change since start keeps a result from being stored, for Holding in the next run; nil when
// there are more than a start holds.
func (s Results) Rewritten(ins []Input, start Start) []string {
	out := s.changes(ins, start, maxHeld+1)
	if len(out) > maxHeld {
		return nil
	}
	return out
}

// Begin takes the Start, at time at, of a test that is about to run in dir.
func (s Results) Begin(dir string, at time.Time) Start {
	b := Start{dirs: map[string]map[string]bool{}}
	n := 0
	var list func(dir string, all bool)
	list = func(dir string, all bool) {
		rel, ok := s.rel(dir)
		if !ok || n > startEntries {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		names := make(map[string]bool, len(entries))
		for _, e := range entries {
			names[e.Name()] = true
		}
		b.dirs[rel] = names
		n += len(entries)
		for _, e := range entries {
			if e.IsDir() && (all || e.Name() == "testdata") {
				list(filepath.Join(dir, e.Name()), true)
			}
		}
	}
	list(dir, false)
	if dir != s.Root {
		list(s.Root, false)
	}
	list(filepath.Join(s.Root, gitDir), false)
	b.at = at
	return b
}

func (s Results) changed(ins []Input, start Start) string {
	for _, name := range s.changes(ins, start, 1) {
		return name
	}
	return ""
}

func (s Results) changes(ins []Input, start Start, limit int) []string {
	var out []string
	seen := map[string]bool{}
	add := func(name string) bool {
		if !seen[name] && !s.asFound(name, start) {
			seen[name] = true
			out = append(out, name)
		}
		return len(out) < limit
	}
	for _, in := range ins {
		if in.Op == "getenv" || in.Op == "chdir" || in.Op == opIgnored {
			continue
		}
		if s.moved(in, start) && !add(in.Name) {
			return out
		}
	}
	return out
}

func (s Results) moved(in Input, start Start) bool {
	p := filepath.Join(s.Root, filepath.FromSlash(in.Name))
	byTest := in.Op == "open" || in.Op == "stat"
	excused := func(name string) bool { return !byTest && start.own[name] }
	info, err := os.Stat(p)
	switch {
	case err != nil:
		return !excused(in.Name) && s.removed(in.Name, start)
	case !info.IsDir():
		since := start.at
		if excused(in.Name) {
			since = start.end.Add(endSlack)
		}
		return cache.ChangedSince(p, since)
	case byTest || in.Op == opRead:
		was, listed := start.dirs[in.Name]
		if !listed {
			return in.Op == "open" && cache.ChangedSince(p, start.at)
		}
		return !sameNames(p, was, func(name string) bool { return excused(path.Join(in.Name, name)) })
	}
	return false
}

func (s Results) removed(name string, start Start) bool {
	for dir, base := path.Dir(name), path.Base(name); ; dir, base = path.Dir(dir), path.Base(dir) {
		p := filepath.Join(s.Root, filepath.FromSlash(dir))
		if info, err := os.Stat(p); err != nil || !info.IsDir() {
			if dir == "." || strings.HasPrefix(dir, "/") {
				return true
			}
			continue
		}
		if was, ok := start.dirs[dir]; ok {
			return was[base]
		}
		return cache.ChangedSince(p, start.at)
	}
}

func sameNames(dir string, was map[string]bool, excused func(name string) bool) bool {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return false
	}
	kept := 0
	for _, e := range entries {
		switch {
		case was[e.Name()]:
			kept++
		case !excused(e.Name()):
			return false
		}
	}
	return kept == len(was)
}
