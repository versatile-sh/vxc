// Package source finds the Go files of one module the way go list ./... sees them and loads them under build constraints.
package source

import (
	"errors"
	"fmt"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
)

// Files returns every .go file under root in lexical order, skipping nested modules and the directories the go tool ignores.
func Files(root string) ([]string, error) {
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != root && skipDir(p, d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(d.Name(), ".go") && !ignoredName(d.Name()) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

// Load reads a file once and reports false when the build constraints of the default context exclude it.
func Load(path string) ([]byte, bool, error) {
	name := filepath.Base(path)
	if ignoredName(name) || !strings.HasSuffix(name, ".go") || !goodName(&defaultContext, name) {
		return nil, false, nil
	}
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	ok, err := goodHeader(&defaultContext, src)
	if err != nil {
		return nil, false, fmt.Errorf("%s: %v", name, err)
	}
	return src, ok, nil
}

// ModulePath reads the module path from root/go.mod, or returns "" when there is none.
func ModulePath(root string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return modfile.ModulePath(raw), nil
}

var defaultContext = build.Default

func skipDir(path, name string) bool {
	if ignoredName(name) || name == "testdata" || name == "vendor" || name == "node_modules" {
		return true
	}
	_, err := os.Stat(filepath.Join(path, "go.mod"))
	return err == nil
}

func ignoredName(name string) bool {
	return strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}
