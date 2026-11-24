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
	dir := filepath.Dir(file)
	if r := m.Root; len(r) > 0 && filepath.IsAbs(r) && filepath.Clean(r) == r {
		switch {
		case dir == r:
			return "", true
		case len(dir) > len(r) && dir[len(r)] == filepath.Separator && strings.HasPrefix(dir, r) && filepath.IsAbs(dir):
			return filepath.ToSlash(dir[len(r)+1:]), true
		}
	}
	rel, err := filepath.Rel(m.Root, dir)
	rel = filepath.ToSlash(rel)
	if err != nil || rel == ".." || strings.HasPrefix(rel, "../") {
		return "", false
	}
	if rel == "." {
		rel = ""
	}
	return rel, true
}

// Place returns the module-relative directory and the import path of file's package, as Rel and PkgPath.
func (m Module) Place(file string) (rel, pkg string) {
	rel, ok := m.Rel(file)
	switch {
	case !ok:
		return "", ""
	case rel == "":
		return "", m.Path
	}
	return rel, m.Path + "/" + rel
}

// PkgPath returns the import path of the package that holds file, or "" when the file is outside the module.
func (m Module) PkgPath(file string) string {
	_, pkg := m.Place(file)
	return pkg
}
