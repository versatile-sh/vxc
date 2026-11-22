// Package source finds the Go files of one module the way go list ./... sees them and loads them under build constraints.
package source

import (
	"bytes"
	"errors"
	"go/build"
	"io"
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
	var src []byte
	ctx := build.Default
	ctx.OpenFile = func(p string) (io.ReadCloser, error) {
		var err error
		src, err = os.ReadFile(p)
		return io.NopCloser(bytes.NewReader(src)), err
	}
	ok, err := ctx.MatchFile(filepath.Dir(path), filepath.Base(path))
	if err != nil || !ok {
		return nil, false, err
	}
	return src, true, nil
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
