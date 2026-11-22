// Package module places a file inside its Go module from the module path and package import path the engine supplies.
package module

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/go-versatile/port"
)

// Rel returns the package directory relative to the module root ("" at the root), or false when the file is outside a known module.
func Rel(f port.File) (string, bool) {
	if f.Module == "" || f.PkgPath == "" {
		return "", false
	}
	return Within(f.Module, f.PkgPath)
}

// Within returns the module-relative path of an import path, or false when the import is outside the module.
func Within(modulePath, importPath string) (string, bool) {
	if importPath == modulePath {
		return "", true
	}
	return strings.CutPrefix(importPath, modulePath+"/")
}

// Top returns the first element of a module-relative path.
func Top(rel string) string {
	top, _, _ := strings.Cut(rel, "/")
	return top
}

// CompositionRoot reports whether the file is in a main package or under app/ or cmd/.
func CompositionRoot(f port.File, rel string) bool {
	top := Top(rel)
	return f.AST.Name.Name == "main" || top == "app" || top == "cmd"
}

// TestKit reports whether the package is a test-support package, named with a "test" suffix.
func TestKit(rel string) bool {
	return rel != "" && strings.HasSuffix(path.Base(rel), "test")
}

// HasDir reports whether any directory element of the file's module-relative path is one of names; outside a known
// module the slash form of the file's own directory is used.
func HasDir(f port.File, names ...string) bool {
	dir, ok := Rel(f)
	if !ok {
		dir = filepath.ToSlash(filepath.Dir(f.Path))
	}
	for _, e := range strings.Split(dir, "/") {
		if slices.Contains(names, e) {
			return true
		}
	}
	return false
}
