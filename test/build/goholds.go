package build

import (
	"context"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/versatile-sh/vxc/kit/cache"
	"github.com/versatile-sh/vxc/test/recovery"
)

const onlyHits = "case \" $* \" in\n*\" -V=full \"*|*\" -### \"*) exec \"$@\" ;;\nesac\nexit 1\n"

const heldFields = "ImportPath,Dir,Export,BuildID,Error,GoFiles,SFiles,HFiles,EmbedFiles,Imports,CompiledGoFiles,Module"

// GoHolds is what GOCACHE held at one moment of a run that remembers no archives: compiled packages and the names go files its vets under.
type GoHolds struct {
	flags  []string
	began  time.Time
	cancel context.CancelFunc
	done   chan struct{}
	all    map[string]heldPackage
	empty  bool
}

type heldPackage struct {
	listed
	BuildID            string
	HFiles, EmbedFiles []string
}

// AskGoHolds starts the go command that answers, over the tests of the patterns too when tests is set; nil where it cannot be asked.
func AskGoHolds(ctx context.Context, dir string, env []string, in Instrument, patterns []string, tests bool, now time.Time) *GoHolds {
	if runtime.GOOS == "windows" || in.Race || in.Trimpath || in.Fuzz || in.Cover != nil || len(in.Overlay)+len(in.Gcflags)+len(in.Asmflags) > 0 {
		return nil
	}
	sh, err := exec.LookPath("sh")
	if err != nil || strings.ContainsAny(sh+os.TempDir(), "'\"") {
		return nil
	}
	flags, err := in.listFlags("", "", dir)
	if err != nil {
		return nil
	}
	ctx, cancel := context.WithCancel(ctx)
	h := &GoHolds{flags: flags, began: now, cancel: cancel, done: make(chan struct{}), all: map[string]heldPackage{}}
	recovery.Go(ctx, func() {
		defer close(h.done)
		work, err := os.MkdirTemp("", "vxtest-holds-")
		if err != nil {
			return
		}
		defer os.RemoveAll(work)
		script := filepath.Join(work, "hits.sh")
		if writeFile(script, []byte(onlyHits)) != nil {
			return
		}
		args := slices.Concat([]string{"-export", "-deps"}, flags, []string{"-toolexec='" + sh + "' '" + script + "'"})
		if tests {
			args = append(args, "-test")
		}
		all, err := listAs[heldPackage](ctx, dir, env, heldFields, append(args, patterns...))
		if err != nil {
			return
		}
		for _, l := range all {
			if l.Error != nil {
				l.Export, l.BuildID = "", ""
			}
			h.all[l.ImportPath] = l
		}
	})
	return h
}

// HoldsNothing is the answer of an empty GOCACHE, which needs no command, and nil for any other; goEnv holds go env values, env the environment.
func HoldsNothing(goEnv map[string]string, env []string) *GoHolds {
	served := func(kv string) bool { return strings.HasPrefix(kv, "GOCACHEPROG=") && kv != "GOCACHEPROG=" }
	if goEnv["GOCACHEPROG"] != "" || slices.ContainsFunc(env, served) || !emptyGoCache(goEnv["GOCACHE"]) {
		return nil
	}
	h := &GoHolds{cancel: func() {}, done: make(chan struct{}), all: map[string]heldPackage{}, empty: true}
	close(h.done)
	return h
}

// Close ends the command if it still runs.
func (h *GoHolds) Close() {
	if h != nil {
		h.cancel()
		<-h.done
	}
}

func (h *GoHolds) of(n *Node) (heldPackage, bool) {
	if h == nil || n == nil {
		return heldPackage{}, false
	}
	<-h.done
	l, ok := h.all[n.ImportPath]
	return l, ok && l.Export != "" && (n.Standard || h.sameSources(n, l))
}

func (h *GoHolds) sameSources(n *Node, l heldPackage) bool {
	for _, names := range [][2][]string{{l.GoFiles, n.GoFiles}, {l.SFiles, n.SFiles}, {l.HFiles, n.HFiles}, {l.EmbedFiles, n.EmbedFiles}} {
		if !maps.Equal(setOf(names[0]), setOf(names[1])) {
			return false
		}
	}
	return l.Dir == n.Dir && !slices.ContainsFunc(n.sources(), h.touched) && moduleGoVersion(l.Module) == moduleGoVersion(n.Module)
}

func setOf(names []string) map[string]bool {
	out := make(map[string]bool, len(names))
	for _, n := range names {
		out[n] = true
	}
	return out
}

func (h *GoHolds) touched(path string) bool {
	_, err := os.Stat(path)
	return err != nil || cache.ChangedSince(path, h.began)
}

// Remembers tells whether the cache holds a set of standard archives, so that a run over it is not the first.
func (o *Objects) Remembers() bool {
	if o == nil {
		return false
	}
	found, err := filepath.Glob(filepath.Join(o.dir, stdMemoDir, "*", stdMemoFile))
	return err != nil || len(found) > 0
}

func (s *schedBatch) askGo(ctx context.Context, in Instrument, tested []string, asked *GoHolds) {
	switch {
	case asked.answers(in, s.dir):
		s.holds = asked
	case !s.std.first:
		var ids []string
		for _, id := range s.std.ids {
			if !strings.HasPrefix(id, "vendor/") {
				ids = append(ids, id)
			}
		}
		s.holds = AskGoHolds(ctx, s.dir, s.c.asked, in, ids, false, s.c.objs.now())
	default:
		s.holds = AskGoHolds(ctx, s.dir, s.c.asked, in, tested, true, s.c.objs.now())
	}
}

func (h *GoHolds) answers(in Instrument, dir string) bool {
	if h == nil || h.empty {
		return h != nil
	}
	flags, err := in.listFlags("", "", dir)
	return err == nil && slices.Equal(flags, h.flags)
}

func (s *schedBatch) held(n *Node) string {
	l, ok := s.holds.of(n)
	if !ok || slices.ContainsFunc(n.Imports, func(imp string) bool { return !s.sameAsHeld(imp) }) {
		return ""
	}
	return l.Export
}

func (s *schedBatch) sameAsHeld(path string) bool {
	n := s.nodes[path]
	if path == "unsafe" || path == "C" {
		return true
	}
	theirs := s.holds.all[path].Export
	if n == nil {
		return s.graph.nodes[path] != nil && s.held(s.graph.nodes[path]) != ""
	}
	out := s.export(path)
	return out != "" && theirs != "" && n.held || s.sameExport(out, theirs)
}

func (s *schedBatch) takeHeld(n *Node, out string) bool {
	s.nodes[n.ImportPath].held = placed(s.held(n), out)
	return s.nodes[n.ImportPath].held
}

func (b *Batch) heldTest(test string) func(pkg string) string {
	if b.sched == nil || b.sched.holds == nil {
		return nil
	}
	return func(pkg string) string { return b.sched.held(b.sched.graph.nodes[pkg+" ["+test+".test]"]) }
}

func placed(archive, out string) bool { return archive != "" && place(nil, archive, out) == nil }

func (s *schedBatch) heldClosure() (map[string]listed, bool) {
	out := map[string]listed{}
	for id, n := range s.nodes {
		if !n.exported || id == "unsafe" {
			continue
		}
		l, ok := s.holds.of(n.pkg)
		if !ok {
			return nil, false
		}
		out[id] = l.listed
	}
	return out, true
}
