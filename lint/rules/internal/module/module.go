// Package module places a file inside its Go module from the module path and package import path the engine supplies.
package module

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

// Rel returns the package directory relative to the module root ("" at the root), or false when the file is outside a known module.
func Rel(f port.File) (string, bool) {
	return f.Rel, f.Module != "" && f.PkgPath != ""
}

// Within returns the module-relative path of an import path, or false when the import is outside the module.
func Within(modulePath, importPath string) (string, bool) {
	if importPath == modulePath {
		return "", true
	}
	if len(importPath) > len(modulePath) && importPath[len(modulePath)] == '/' && strings.HasPrefix(importPath, modulePath) {
		return importPath[len(modulePath)+1:], true
	}
	return importPath, false
}

// Top returns the first element of a module-relative path.
func Top(rel string) string {
	top, _, _ := strings.Cut(rel, "/")
	return top
}

var defaultRoots = []string{"app", "cmd"}

// Roots returns the configured composition-root folders, or app and cmd when none are configured (nil).
func Roots(configured []string) []string {
	if configured != nil {
		return configured
	}
	return defaultRoots
}

// CompositionRoot reports whether package pkg, at rel, is a main package or under one of the root folders.
func CompositionRoot(pkg, rel string, roots []string) bool {
	return pkg == "main" || slices.Contains(roots, Top(rel))
}

// TestKit reports whether the package is a test-support package, named with a "test" suffix.
func TestKit(rel string) bool {
	return rel != "" && strings.HasSuffix(path.Base(rel), "test")
}

// HasDir reports whether any directory element of the file's module-relative path is one of names; outside a known
// module the slash form of the file's own directory is used.
func HasDir(f port.File, names ...string) bool {
	if len(names) == 0 {
		return false
	}
	dir, ok := Rel(f)
	if !ok {
		dir = filepath.ToSlash(filepath.Dir(f.Path))
	}
	for {
		e, rest, more := strings.Cut(dir, "/")
		if slices.Contains(names, e) {
			return true
		}
		if !more {
			return false
		}
		dir = rest
	}
}
