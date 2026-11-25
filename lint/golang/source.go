// Package golang is the Go front end: it finds the Go files of one module the way go list ./... sees them and loads them under build constraints.
package golang

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"

	"golang.org/x/mod/modfile"
)

// Files returns every .go file under root in lexical order, skipping nested modules and the directories the go tool ignores.
// A symlinked root is resolved first; a symlink to a directory is not a Go file.
func Files(root string) ([]string, error) {
	var out []string
	err := WalkFiles(root, func(p string) bool {
		out = append(out, p)
		return true
	})
	return out, err
}

// WalkFiles calls emit with each file Files would return, in the same order, while the directories are still being read; it stops when emit returns false.
func WalkFiles(root string, emit func(path string) bool) error { return WalkFilesExt(root, "", emit) }

// WalkFilesExt is WalkFiles that also emits, in the same order, each file with the extension ext (".proto"), under the same directory rules.
func WalkFilesExt(root, ext string, emit func(path string) bool) error {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	info, err := os.Lstat(root)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		if d := fs.FileInfoToDirEntry(info); goFile(root, d) || extFile(root, d, ext) {
			emit(root)
		}
		return nil
	}
	w := &walk{root: root, sem: make(chan struct{}, walkers), ext: ext}
	defer w.wg.Wait()
	defer w.stopped.Store(true)
	n := w.dir(root)
	_, err = n.emit(emit)
	return err
}

const walkers = 16

type walk struct {
	root    string
	ext     string
	sem     chan struct{}
	wg      sync.WaitGroup
	stopped atomic.Bool
}

type dirNode struct {
	parts []part
	err   error
	ready chan struct{}
}

type part struct {
	file string
	sub  *dirNode
}

func (w *walk) dir(dir string) *dirNode {
	n := &dirNode{ready: make(chan struct{})}
	w.wg.Go(func() { w.read(n, dir) })
	return n
}

func (w *walk) read(n *dirNode, dir string) {
	defer close(n.ready)
	if w.stopped.Load() {
		return
	}
	w.sem <- struct{}{}
	entries, err := os.ReadDir(dir)
	<-w.sem
	if err != nil {
		n.err = err
		return
	}
	n.parts = make([]part, len(entries))
	underVendor := dir != w.root && filepath.Base(dir) == "vendor"
	for i, d := range entries {
		p := filepath.Join(dir, d.Name())
		switch {
		case d.IsDir():
			if !skipDir(p, d.Name(), underVendor) {
				n.parts[i].sub = w.dir(p)
			}
		case goFile(p, d), extFile(p, d, w.ext):
			n.parts[i].file = p
		}
	}
}

func (n *dirNode) emit(f func(string) bool) (bool, error) {
	<-n.ready
	if n.err != nil {
		return true, n.err
	}
	for i := range n.parts {
		if file := n.parts[i].file; file != "" && !f(file) {
			return false, nil
		}
		if sub := n.parts[i].sub; sub != nil {
			if more, err := sub.emit(f); !more || err != nil {
				return more, err
			}
		}
	}
	return true, nil
}

func extFile(path string, d fs.DirEntry, ext string) bool {
	return ext != "" && strings.HasSuffix(d.Name(), ext) && !ignoredName(d.Name()) && !linksToDir(path, d)
}

func goFile(path string, d fs.DirEntry) bool {
	return strings.HasSuffix(d.Name(), ".go") && !ignoredName(d.Name()) && !linksToDir(path, d)
}

// Locate finds the module that holds dir by walking up to the nearest go.mod and returns its absolute root and path.
// A directory with no go.mod above it returns itself with an empty path, and one under a go.work is an error, as for go list.
func Locate(dir string) (root, path string, err error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", "", err
	}
	if abs, err = filepath.EvalSymlinks(abs); err != nil {
		return "", "", err
	}
	for d := abs; ; d = filepath.Dir(d) {
		if regular(filepath.Join(d, "go.mod")) {
			path, err = ModulePath(d)
			return d, path, err
		}
		if filepath.Dir(d) == d {
			break
		}
	}
	for d := abs; ; d = filepath.Dir(d) {
		if w := filepath.Join(d, "go.work"); regular(w) {
			return "", "", fmt.Errorf("%s is not inside a module but %s is a workspace: lint one of its modules", abs, w)
		}
		if filepath.Dir(d) == d {
			return abs, "", nil
		}
	}
}

// ModulePath reads the module path from root/go.mod, or returns "" when there is none.
func ModulePath(root string) (string, error) {
	file := filepath.Join(root, "go.mod")
	if !regular(file) {
		return "", nil
	}
	raw, err := os.ReadFile(file)
	if err != nil {
		return "", err
	}
	path := modfile.ModulePath(raw)
	if path == "" {
		return "", errors.New(file + " has no module directive")
	}
	return path, nil
}

func skipDir(path, name string, underVendor bool) bool {
	return underVendor || ignoredName(name) || name == "testdata" || regular(filepath.Join(path, "go.mod"))
}

func ignoredName(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

func regular(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func linksToDir(path string, d fs.DirEntry) bool {
	if d.Type()&fs.ModeSymlink == 0 {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
