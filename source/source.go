// Package source finds the Go files of one module the way go list ./... sees them and loads them under build constraints.
package source

import (
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

// Load reads a file and reports false when the build constraints of the default context exclude it.
func Load(path string) ([]byte, bool, error) {
	ok, err := build.Default.MatchFile(filepath.Dir(path), filepath.Base(path))
	if err != nil || !ok {
		return nil, false, err
	}
	src, err := os.ReadFile(path)
	return src, err == nil, err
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
