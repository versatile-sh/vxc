// Package module places a file inside its Go module from the module path and package import path the engine supplies.
package module

import (
	"path"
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
