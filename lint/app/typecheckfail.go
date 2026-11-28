package app

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

// loadFailures mirrors how golangci-lint reports packages that go list cannot load or build.
type loadFailures struct {
	pkgs map[string]*listedPackage
	leaf map[string]string
	bare map[string][]string
	memo map[string]bool
	cwd  string
}

func newLoadFailures(all []listedPackage) *loadFailures {
	f := &loadFailures{pkgs: map[string]*listedPackage{}, leaf: map[string]string{}, bare: map[string][]string{}, memo: map[string]bool{}}
	f.cwd, _ = os.Getwd()
	for i := range all {
		p := &all[i]
		if p.ForTest == "" && !strings.Contains(p.ImportPath, " ") {
			f.pkgs[p.ImportPath] = p
		}
		for _, e := range p.DepsErrors {
			if e.Pos == "" && !strings.HasPrefix(e.Err, "# ") && len(e.ImportStack) >= 2 {
				importer, _, _ := strings.Cut(e.ImportStack[len(e.ImportStack)-2], " ")
				if msg := strings.TrimRight(e.Err, "\n"); !slices.Contains(f.bare[importer], msg) {
					f.bare[importer] = append(f.bare[importer], msg)
				}
			}
			if e.Pos != "" || !strings.HasPrefix(e.Err, "# ") {
				continue
			}
			head, _, _ := strings.Cut(strings.TrimPrefix(e.Err, "# "), "\n")
			if _, ok := f.leaf[head]; !ok {
				f.leaf[head] = strings.TrimRight(e.Err, "\n")
			}
		}
	}
	return f
}

func (f *loadFailures) broken(path string) bool {
	if v, ok := f.memo[path]; ok {
		return v
	}
	f.memo[path] = false
	_, compiled := f.leaf[path]
	p := f.pkgs[path]
	if p == nil {
		f.memo[path] = compiled
		return compiled
	}
	bad := p.Error != nil || compiled || slices.ContainsFunc(p.Imports, f.broken)
	f.memo[path] = bad
	return bad
}

func (f *loadFailures) display(abs string) string {
	if f.cwd != "" {
		if rel, err := filepath.Rel(f.cwd, abs); err == nil && !strings.HasPrefix(rel, "..") {
			return rel
		}
	}
	return abs
}

func (f *loadFailures) importSpecs(dir string, files []string) []importSpec {
	var out []importSpec
	fset := token.NewFileSet()
	for _, name := range files {
		path := filepath.Join(dir, name)
		file, _ := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if file == nil {
			continue
		}
		for _, s := range file.Imports {
			p, err := strconv.Unquote(s.Path.Value)
			if err != nil {
				continue
			}
			pos := fset.Position(s.Path.Pos())
			out = append(out, importSpec{file: path, line: pos.Line, col: pos.Column, path: p})
		}
	}
	return out
}

type importSpec struct {
	file      string
	line, col int
	path      string
}

func (f *loadFailures) chain(path string) string {
	p := f.pkgs[path]
	if p == nil {
		if out, ok := f.leaf[path]; ok {
			return "-: " + out
		}
		return ""
	}
	if e := p.Error; e != nil {
		pos := e.Pos
		if pos == "" {
			pos = "-"
		}
		return pos + ": " + strings.TrimRight(e.Err, "\n")
	}
	if out, ok := f.leaf[path]; ok {
		return "-: " + out
	}
	for _, s := range f.importSpecs(p.Dir, slices.Concat(p.GoFiles, p.CgoFiles)) {
		if f.broken(s.path) {
			return f.display(s.file) + ":" + strconv.Itoa(s.line) + ":" + strconv.Itoa(s.col) + ": could not import " + s.path + " (" + f.chain(s.path) + ")"
		}
	}
	return ""
}

func unitWeight(u typecheckUnit) int64 {
	var n int64
	for _, name := range u.files {
		if st, err := os.Stat(filepath.Join(u.pkg.Dir, name)); err == nil {
			n += st.Size()
		}
	}
	return n
}

func (f *loadFailures) direct(u typecheckUnit) bool {
	path, _, _ := strings.Cut(u.pkg.ImportPath, " ")
	return u.pkg.Error != nil && u.pkg.Error.Pos == "" && !strings.HasPrefix(u.pkg.Error.Err, "# ") || len(f.bare[path]) > 0 || slices.ContainsFunc(u.pkg.Imports, func(imp string) bool {
		path, _, _ := strings.Cut(imp, " ")
		return f.broken(path)
	})
}

// first picks the one package golangci-lint reports among those with a direct load failure: the smallest.
func (f *loadFailures) first(units []typecheckUnit) (typecheckUnit, bool) {
	var best typecheckUnit
	var bestW int64
	found := false
	for _, u := range units {
		if !f.direct(u) {
			continue
		}
		w := unitWeight(u)
		if !found || w < bestW || (w == bestW && u.pkg.Dir < best.pkg.Dir) {
			best, bestW, found = u, w, true
		}
	}
	return best, found
}

func (f *loadFailures) report(u typecheckUnit, name func(string) string) (issues []port.Finding, logged []string) {
	if e := u.pkg.Error; e != nil {
		if e.Pos != "" || strings.HasPrefix(e.Err, "# ") {
			return nil, nil
		}
		return nil, []string{strings.TrimRight(e.Err, "\n")}
	}
	if path, _, _ := strings.Cut(u.pkg.ImportPath, " "); len(f.bare[path]) > 0 {
		return nil, f.bare[path]
	}
	for _, s := range f.importSpecs(u.pkg.Dir, u.files) {
		if f.broken(s.path) {
			issues = append(issues, port.Finding{Pos: token.Position{Filename: name(s.file), Line: s.line, Column: s.col}, Rule: typecheckRule, Message: "could not import " + s.path + " (" + f.chain(s.path) + ")"})
		}
	}
	return issues, nil
}
