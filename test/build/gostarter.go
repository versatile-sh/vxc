package build

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/versatile-sh/vxc/test/sched"
)

const (
	goForTests = "go list -export for tests that start go"
	goGrace    = 5 * time.Second
	goMadeFile = "gomade.json"
	goMadeKept = 64

	goCacheProbes = 16
)

type goStarter struct {
	dir    string
	sums   []string
	export string
}

func (s *schedBatch) findGoStarters(g *Graph, pkgs []Package, in Instrument) {
	if s.std == nil || s.std.found == nil || in.Cover != nil || len(in.Overlay) > 0 || len(s.c.flags) > 0 {
		return
	}
	made := s.goArchivesMade()
	lost := s.lostGoArchives(made)
	empty := sync.OnceValue(func() bool { return emptyGoCache(s.env["GOCACHE"]) })
	for _, p := range pkgs {
		n, ok := g.nodes[p.ImportPath]
		if !ok || lost[n.Dir] || n.Name == "main" || n.Error != nil || s.nodes[p.ImportPath] != nil && s.nodes[p.ImportPath].exported || !startsGo(p) {
			continue
		}
		if made[n.Dir] == "" && empty() {
			continue
		}
		sums, err := fileSums(n.sources())
		if err != nil {
			continue
		}
		if s.starters == nil {
			s.starters = map[string]*goStarter{}
		}
		s.starters[p.ImportPath] = &goStarter{dir: n.Dir, sums: sums}
	}
}

func (s *schedBatch) goTask() sched.Task {
	share := max(1, s.budget/2)
	return sched.Task{ID: goForTests, Cost: math.MaxInt32, Weight: share, Run: func(ctx context.Context) error {
		s.compileStarters(ctx, share)
		return nil
	}}
}

func (s *schedBatch) compileStarters(ctx context.Context, processes int) {
	ids := slices.Sorted(maps.Keys(s.starters))
	args := []string{"list", "-e", "-buildvcs=false", "-export", "-p=" + strconv.Itoa(processes), s.tagFlag, "-f", "{{.ImportPath}}\t{{.Export}}"}
	cmd := scopedCommand(ctx, s.c.asked, "go", append(args, ids...)...)
	cmd.Dir, cmd.Env = s.dir, s.c.asked
	cmd.Cancel = func() error { return cmd.Process.Signal(os.Interrupt) }
	cmd.WaitDelay = goGrace
	out, err := OutputBelow(cmd)
	if err != nil {
		return
	}
	for line := range strings.Lines(string(out)) {
		id, export, _ := strings.Cut(strings.TrimSuffix(line, "\n"), "\t")
		if st := s.starters[id]; st != nil {
			st.export = export
		}
	}
	s.noteGoArchives()
}

func (s *schedBatch) lostGoArchives(made map[string]string) map[string]bool {
	lost := map[string]bool{}
	for dir, export := range made {
		if !exists(export) {
			lost[dir] = true
			delete(made, dir)
		}
	}
	if len(lost) > 0 {
		s.saveGoArchives(made)
	}
	return lost
}

func emptyGoCache(dir string) bool {
	if dir == "" || dir == "off" {
		return false
	}
	for i := range goCacheProbes {
		entries, err := os.ReadDir(filepath.Join(dir, fmt.Sprintf("%02x", i)))
		if err == nil && slices.ContainsFunc(entries, func(e os.DirEntry) bool { return strings.HasSuffix(e.Name(), "-d") }) {
			return false
		}
	}
	return true
}

func (s *schedBatch) noteGoArchives() {
	made := s.goArchivesMade()
	for _, st := range s.starters {
		if st.export != "" {
			made[st.dir] = st.export
		}
	}
	s.saveGoArchives(made)
}

func (s *schedBatch) goArchivesMade() map[string]string {
	made := map[string]string{}
	if raw, err := readFile(filepath.Join(s.c.objs.Dir(), goMadeFile)); err != nil || json.Unmarshal(raw, &made) != nil || made == nil {
		return map[string]string{}
	}
	return made
}

func (s *schedBatch) saveGoArchives(made map[string]string) {
	for dir := range made {
		if len(made) <= goMadeKept {
			break
		}
		delete(made, dir)
	}
	if raw, err := json.Marshal(made); err == nil {
		_ = publish(s.c.objs.Storing, s.c.objs.Dir(), filepath.Join(s.c.objs.Dir(), goMadeFile), raw)
	}
}

func (s *schedBatch) takeStarter(n *Node, out string) bool {
	st := s.starters[n.ImportPath]
	if st == nil || st.export == "" {
		return false
	}
	if sums, err := fileSums(n.sources()); err != nil || !slices.Equal(sums, st.sums) {
		return false
	}
	return copyArchive(st.export, out) == nil
}

func startsGo(p Package) bool {
	return slices.ContainsFunc(slices.Concat(p.TestGoFiles, p.XTestGoFiles), func(name string) bool {
		src, err := readFile(filepath.Join(p.Dir, name))
		if err != nil || !bytes.Contains(src, []byte(`"os/exec"`)) || !bytes.Contains(src, []byte(`"go"`)) {
			return false
		}
		f, err := parser.ParseFile(token.NewFileSet(), name, src, parser.SkipObjectResolution)
		return err == nil && callsGo(f)
	})
}

func callsGo(f *ast.File) bool {
	pkg := ""
	for _, im := range f.Imports {
		if path, err := strconv.Unquote(im.Path.Value); err == nil && path == "os/exec" {
			pkg = "exec"
			if im.Name != nil {
				pkg = im.Name.Name
			}
		}
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && pkg != "" && !found {
			found = namesGo(call, pkg)
		}
		return !found
	})
	return found
}

func namesGo(call *ast.CallExpr, pkg string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	i, known := map[string]int{"Command": 0, "CommandContext": 1}[sel.Sel.Name]
	if !ok || id.Name != pkg || !known || i >= len(call.Args) {
		return false
	}
	lit, ok := call.Args[i].(*ast.BasicLit)
	return ok && lit.Kind == token.STRING && strings.Trim(lit.Value, "\"`") == "go"
}
func copyArchive(from, to string) (err error) {
	in, err := openFile(from, os.O_RDONLY)
	if err != nil {
		return err
	}
	defer in.Close()
	w, err := openFile(to, os.O_WRONLY|os.O_CREATE|os.O_TRUNC)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, w.Close()) }()
	_, err = io.Copy(w, in)
	return err
}
