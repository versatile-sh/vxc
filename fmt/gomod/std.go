package gomod

import (
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/versatile-sh/vxc/fmt/internal/stdlib"
)

// StdPackages lists the standard library import paths of the toolchain at goroot: every directory of goroot/src with a
// non-test Go file, outside cmd, internal, vendor and testdata; without a readable goroot, the pinned x/tools table.
func StdPackages(goroot string) map[string]bool {
	std := map[string]bool{}
	src := filepath.Join(goroot, "src")
	err := filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != src && (name == "cmd" && filepath.Dir(path) == src || name == "internal" || name == "vendor" || name == "testdata" ||
				strings.HasPrefix(name, "_") || strings.HasPrefix(name, ".")) {
				return filepath.SkipDir
			}
			return nil
		}
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			if rel, err := filepath.Rel(src, filepath.Dir(path)); err == nil && rel != "." {
				std[filepath.ToSlash(rel)] = true
			}
		}
		return nil
	})
	if goroot == "" || err != nil || len(std) == 0 {
		std = map[string]bool{}
		for p := range stdlib.PackageSymbols() {
			std[p] = true
		}
	}
	return std
}
