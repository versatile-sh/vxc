// Package golang is the Go front end: it finds the Go files of one module the way go list ./... sees them and loads them under build constraints.
package golang

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// Files returns every .go file under root in lexical order, skipping nested modules and the directories the go tool ignores.
// A symlinked root is resolved first; a symlink to a directory is not a Go file.
func Files(root string) ([]string, error) {
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	var out []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skipDir(p, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") && !ignoredName(d.Name()) && !linksToDir(p, d) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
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

func skipDir(path, name string) bool {
	return ignoredName(name) || name == "testdata" || name == "vendor" || regular(filepath.Join(path, "go.mod"))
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
