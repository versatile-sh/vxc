package load

import (
	"errors"
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// IgnoredFiles returns the absolute paths of the .go files in dir that the build of cfg excludes, as go/build decides:
// go list's IgnoredGoFiles. Excluded non-Go files (.s, .c) are not listed, as golangci-lint does not pass them.
func IgnoredFiles(cfg Config, dir string) []string {
	ctx := buildContext(cfg)
	if m := newMatcher(ctx); m != nil {
		if out, ok := m.ignored(dir); ok {
			return out
		}
	}
	bp, _ := ctx.ImportDir(dir, 0)
	if bp == nil {
		return nil
	}
	out := make([]string, 0, len(bp.IgnoredGoFiles))
	for _, f := range bp.IgnoredGoFiles {
		out = append(out, filepath.Join(dir, f))
	}
	slices.Sort(out)
	return out
}

func (m *matcher) ignored(dir string) ([]string, bool) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, false
	}
	s := m.get()
	defer m.put(s)
	out := make([]string, 0, 4)
	for _, e := range ents {
		name := e.Name()
		if e.IsDir() || name[0] == '_' || name[0] == '.' || fileExt(name) != ".go" {
			continue
		}
		path := filepath.Join(dir, name)
		switch t := e.Type(); {
		case t == fs.ModeSymlink:
			if fi, err := os.Stat(path); err == nil && fi.IsDir() {
				continue
			}
		case t != 0:
			return nil, false
		}
		if !m.goodName(name) {
			out = append(out, path)
			continue
		}
		match, ok := m.file(s, path)
		if !ok {
			return nil, false
		}
		if !match {
			out = append(out, path)
			continue
		}
		isTest := strings.HasSuffix(name, "_test.go")
		switch {
		case s.cgo && isTest:
			return nil, false
		case s.cgo && !m.cgo, string(s.src[s.pkg.start:s.pkg.end]) == "documentation":
			out = append(out, path)
		}
	}
	slices.Sort(out)
	return out, true
}

var otherExts = []string{".c", ".cc", ".cpp", ".cxx", ".m", ".h", ".hh", ".hpp", ".hxx", ".f", ".F", ".for", ".f90", ".s", ".S", ".sx", ".swig", ".swigcxx", ".syso"}

// OtherFiles returns the absolute paths of the non-Go source files in dir that the build of cfg keeps, in go list's
// order (CFiles, CXXFiles, MFiles, HFiles, FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles): go/packages' OtherFiles.
func OtherFiles(cfg Config, dir string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(ents, func(e os.DirEntry) bool { return !e.IsDir() && slices.Contains(otherExts, fileExt(e.Name())) }) {
		return nil, nil
	}
	ctx := buildContext(cfg)
	bp, err := ctx.ImportDir(dir, 0)
	if noGo := (*build.NoGoError)(nil); err != nil && !errors.As(err, &noGo) {
		return nil, err
	}
	var out []string
	for _, files := range [][]string{bp.CFiles, bp.CXXFiles, bp.MFiles, bp.HFiles, bp.FFiles, bp.SFiles, bp.SwigFiles, bp.SwigCXXFiles, bp.SysoFiles} {
		for _, f := range files {
			out = append(out, filepath.Join(dir, f))
		}
	}
	return out, nil
}
