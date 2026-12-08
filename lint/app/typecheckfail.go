package app

import (
	"errors"
	"go/ast"
	"go/build"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
)

type loadFailures struct {
	pkgs map[string]*listedPackage
	byID map[string]*listedPackage
	leaf map[string]string
	bare map[string][]bareError
	memo map[string]bool
	cwd  string
}

func newLoadFailures(all []listedPackage) *loadFailures {
	f := &loadFailures{pkgs: map[string]*listedPackage{}, byID: map[string]*listedPackage{}, leaf: map[string]string{}, bare: map[string][]bareError{}, memo: map[string]bool{}}
	f.cwd, _ = os.Getwd()
	for i := range all {
		p := &all[i]
		f.byID[p.ImportPath] = p
		if p.ForTest == "" && !strings.Contains(p.ImportPath, " ") {
			f.pkgs[p.ImportPath] = p
		}
		for _, e := range p.DepsErrors {
			if e.Pos == "" && !strings.HasPrefix(e.Err, "# ") && len(e.ImportStack) >= 2 {
				importer, _, _ := strings.Cut(e.ImportStack[len(e.ImportStack)-2], " ")
				imported, _, _ := strings.Cut(e.ImportStack[len(e.ImportStack)-1], " ")
				if b := (bareError{imported, strings.TrimRight(e.Err, "\n")}); !slices.Contains(f.bare[importer], b) {
					f.bare[importer] = append(f.bare[importer], b)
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

func (f *loadFailures) shorten(msg string) string {
	if f.cwd == "" {
		return msg
	}
	return strings.ReplaceAll(strings.ReplaceAll(msg, f.cwd+"/", ""), f.cwd, "")
}

type bareError struct {
	imported, msg string
}

func (f *loadFailures) relative(msg string) string {
	head, abs, ok := strings.Cut(msg, " in /")
	if !ok {
		return msg
	}
	return head + " in " + f.display("/"+abs)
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
		return pos + ": " + f.relative(strings.TrimRight(e.Err, "\n"))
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

func (f *loadFailures) direct(u typecheckUnit) bool {
	path, _, _ := strings.Cut(u.pkg.ImportPath, " ")
	return u.pkg.Error != nil && u.pkg.Error.Pos == "" && !strings.HasPrefix(u.pkg.Error.Err, "# ") || len(f.bare[path]) > 0 || slices.ContainsFunc(u.pkg.Imports, func(imp string) bool {
		path, _, _ := strings.Cut(imp, " ")
		return f.broken(path)
	})
}

func (f *loadFailures) report(u typecheckUnit, name func(string) string) (issues []port.Finding, logged []string) {
	if e := u.pkg.Error; e != nil {
		if e.Pos != "" || strings.HasPrefix(e.Err, "# ") {
			return nil, nil
		}
		if len(u.files) == 0 {
			return nil, []string{strings.TrimRight(e.Err, "\n")}
		}
		msg, ok := importCycle(e)
		if !ok {
			msg = f.shorten(strings.TrimSpace(e.Err))
		}
		return []port.Finding{{Pos: token.Position{Filename: name(filepath.Join(u.pkg.Dir, u.files[0])), Line: 1}, Rule: typecheckRule, Message: ": " + msg}}, nil
	}
	specs := f.importSpecs(u.pkg.Dir, u.files)
	path, _, _ := strings.Cut(u.pkg.ImportPath, " ")
	for _, b := range f.bare[path] {
		at := slices.IndexFunc(specs, func(s importSpec) bool { return s.path == b.imported })
		if at < 0 {
			logged = append(logged, b.msg)
			continue
		}
		s := specs[at]
		issues = append(issues, port.Finding{Pos: token.Position{Filename: name(s.file), Line: s.line, Column: s.col}, Rule: typecheckRule, Message: "could not import " + s.path + " (-: " + f.relative(b.msg) + ")"})
	}
	seen := map[string]bool{}
	for _, s := range specs {
		if !seen[s.path] && f.broken(s.path) {
			seen[s.path] = true
			issues = append(issues, port.Finding{Pos: token.Position{Filename: name(s.file), Line: s.line, Column: s.col}, Rule: typecheckRule, Message: "could not import " + s.path + " (" + f.chain(s.path) + ")"})
		}
	}
	return issues, logged
}

func importCycle(e *listError) (string, bool) {
	msg := strings.TrimSpace(e.Err)
	if msg != "import cycle not allowed" && msg != "import cycle not allowed in test" || len(e.ImportStack) == 0 {
		return "", false
	}
	stack := make([]string, len(e.ImportStack))
	for i, p := range e.ImportStack {
		stack[i] = strings.TrimSuffix(p, " (test)")
	}
	return msg + ": import stack: [" + strings.Join(stack, " ") + "]", true
}

const cgoNotRun = "cgo preprocessing failed"

var errNoExport = errors.New("no export data")

func (f *loadFailures) check(u typecheckUnit, name func(string) string) []port.Finding {
	files := u.pkg.CompiledGoFiles
	if len(files) == 0 {
		files = slices.Concat(u.pkg.GoFiles, u.pkg.CgoFiles)
	}
	fset := token.NewFileSet()
	var syntax []*ast.File
	for _, file := range files {
		if ext := filepath.Ext(file); ext != ".go" && ext != "" {
			continue
		}
		if !filepath.IsAbs(file) {
			file = filepath.Join(u.pkg.Dir, file)
		}
		parsed, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
		if err != nil {
			return nil
		}
		syntax = append(syntax, parsed)
	}
	exported := func(path string) *listedPackage {
		id := path
		if m, ok := u.pkg.ImportMap[path]; ok {
			id = m
		}
		if p := f.byID[id]; p != nil && p.Error == nil && p.Export != "" {
			return p
		}
		return nil
	}
	gc := importer.ForCompiler(fset, "gc", func(path string) (io.ReadCloser, error) {
		if p := exported(path); p != nil {
			return os.Open(p.Export)
		}
		return nil, errNoExport
	})
	var out []port.Finding
	conf := types.Config{
		Importer: importerFunc(func(path string) (*types.Package, error) {
			switch {
			case path == "unsafe":
				return types.Unsafe, nil
			case path == "C":
				return nil, errors.New(cgoNotRun)
			case exported(path) == nil:
				return nil, errNoExport
			}
			return gc.Import(path)
		}),
		GoVersion: goVersionOf(u.pkg),
		Sizes:     types.SizesFor("gc", build.Default.GOARCH),
		Error: func(err error) {
			te, ok := errors.AsType[types.Error](err)
			if !ok || strings.HasPrefix(te.Msg, "could not import ") && te.Msg != "could not import C ("+cgoNotRun+")" {
				return
			}
			pos := te.Fset.Position(te.Pos)
			out = append(out, port.Finding{Pos: token.Position{Filename: name(pos.Filename), Line: pos.Line, Column: pos.Column}, Rule: typecheckRule, Message: te.Msg})
		},
	}
	path, _, _ := strings.Cut(u.pkg.ImportPath, " ")
	_, _ = conf.Check(path, fset, syntax, nil)
	return out
}

type importerFunc func(path string) (*types.Package, error)

func (f importerFunc) Import(path string) (*types.Package, error) { return f(path) }

func goVersionOf(p listedPackage) string {
	if p.Module != nil && p.Module.GoVersion != "" {
		return "go" + strings.TrimPrefix(p.Module.GoVersion, "go")
	}
	return ""
}
