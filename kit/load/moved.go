package load

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/kit/safe"
)

const lookWorkers = 8

type answers struct {
	l     *loader
	files map[string]cache.Hash
	kinds map[string]pathKind
	dirs  map[string]dirAnswer
	embed map[string][]embedAnswer
	moved bool
}

func (l *loader) given() *answers {
	if l.asked == nil {
		return nil
	}
	a := l.asked
	return l.answers(a.files, a.kinds, a.infos, a.embed, a.moved)
}

func (l *loader) answers(files map[string]cache.Hash, kinds map[string]pathKind, dirs map[string]dirAnswer, embed []embedAnswer, moved bool) *answers {
	a := &answers{l: l, files: files, kinds: kinds, dirs: dirs, embed: make(map[string][]embedAnswer, len(embed)), moved: moved}
	for _, e := range embed {
		a.embed[e.dir] = append(a.embed[e.dir], e)
	}
	return a
}

// Moved returns those of pkgs for which a load would not give the same answer any more, all of them when a module file
// or a vendor directory changed. What cannot be asked again counts as moved; the standard library and module cache are not asked.
func (r *Result) Moved(pkgs []*Package) []*Package {
	a := r.answers
	if a == nil || a.moved || !a.sameFiles() {
		return slices.Clone(pkgs)
	}
	now := &loader{cfg: a.l.cfg, ctx: a.l.ctx, fast: newMatcher(a.l.ctx)}
	at := map[string]int{}
	var dirs []string
	for _, p := range pkgs {
		if _, ok := at[p.Dir]; !ok {
			at[p.Dir] = len(dirs)
			dirs = append(dirs, p.Dir)
		}
	}
	same := make([]bool, len(dirs))
	var next atomic.Int64
	var g safe.Group
	for range min(lookWorkers, runtime.GOMAXPROCS(0), len(dirs)) {
		g.Spawn(func() {
			for i := int(next.Add(1)) - 1; i < len(dirs); i = int(next.Add(1)) - 1 {
				same[i] = a.holds(now, dirs[i])
			}
		})
	}
	g.Wait()
	var out []*Package
	for _, p := range pkgs {
		if !same[at[p.Dir]] {
			out = append(out, p)
		}
	}
	return out
}

func (a *answers) sameFiles() bool {
	for path, want := range a.files {
		b, err := os.ReadFile(filepath.Clean(path))
		if err != nil && !os.IsNotExist(err) || contentSum(b, err) != want {
			return false
		}
	}
	for path, want := range a.kinds {
		if kindAt(path) != want {
			return false
		}
	}
	return true
}

func (a *answers) holds(now *loader, dir string) bool {
	if now.immutable(dir) {
		return true
	}
	was, ok := a.dirs[dir]
	if !ok {
		return false
	}
	if same, _ := now.sameInfo(dir, &was); !same {
		return false
	}
	for _, e := range a.embed[dir] {
		if files, err := resolveEmbed(e.dir, e.patterns); err != nil || !slices.Equal(files, e.files) {
			return false
		}
	}
	return true
}

func (l *loader) sameInfo(dir string, a *dirAnswer) (same, scanned bool) {
	stamp, ok := stampOf(l.entries(dir))
	if ok && a.stamped && stamp == a.stamp {
		return true, false
	}
	p := &Package{Dir: dir}
	enc, fit := encodeInfo(p, l.readDir(p))
	a.stamp, a.stamped = stamp, ok
	return fit && cache.Sum(enc) == a.info, true
}
