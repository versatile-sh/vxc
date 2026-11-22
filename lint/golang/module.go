package golang

import (
	"path/filepath"
	"strings"
)

// Module is the absolute root directory and the module path read from its go.mod; the zero value leaves PkgPath empty.
type Module struct {
	Root string
	Path string
}

// Rel returns the directory of file relative to the module root, "" at the root, or false when the file is outside the module.
func (m Module) Rel(file string) (string, bool) {
	if m.Path == "" {
		return "", false
	}
	rel, err := filepath.Rel(m.Root, filepath.Dir(file))
	rel = filepath.ToSlash(rel)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "." {
		rel = ""
	}
	return rel, true
}

// PkgPath returns the import path of the package that holds file, or "" when the file is outside the module.
func (m Module) PkgPath(file string) string {
	rel, ok := m.Rel(file)
	switch {
	case !ok:
		return ""
	case rel == "":
		return m.Path
	}
	return m.Path + "/" + rel
}
