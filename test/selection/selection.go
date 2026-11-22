// Package selection picks the packages whose tests a change can affect: the packages that own a changed file and
// every package whose test binary imports one of them, with a reason per package. It is pure: no git, no go command.
package selection

import (
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/load"
)

// Class is the trigger class of a changed file, the reason a package is selected.
type Class string

// The trigger classes. Module, Orphan and Outside select every package; Ignored selects none.
const (
	Go         Class = "go"
	Test       Class = "test"
	Embed      Class = "embed"
	Testdata   Class = "testdata"
	Data       Class = "data"
	Cgo        Class = "cgo"
	Constraint Class = "build-constraint"
	Exec       Class = "exec"
	Module     Class = "module"
	Orphan     Class = "orphan-go"
	Outside    Class = "outside"
	Ignored    Class = "ignored"
)

// Change is one changed file: its absolute path and whether the change deleted it.
type Change struct {
	Path    string
	Deleted bool
}

// Input is a change against one load: Root is the repository root, Packages every loaded package (test variants
// included), Universe the packages the patterns matched; a file outside every package selects all unless OutsideNone.
type Input struct {
	Root        string
	Packages    []*load.Package
	Universe    []*load.Package
	Changes     []Change
	Ignore      []string
	OutsideNone bool
}

// Trigger is why a file counts: its class, its path relative to Root and the package that owns it.
type Trigger struct {
	Class   Class  `json:"class"`
	File    string `json:"file"`
	Package string `json:"package,omitempty"`
}

// Selected is one selected package and the first trigger that reached it.
type Selected struct {
	Package string  `json:"package"`
	Trigger Trigger `json:"trigger"`
}

// Result is the selection: All with the triggers that forced it, or the selected packages in Universe order;
// Files classifies every changed file.
type Result struct {
	All      bool       `json:"all"`
	Why      []Trigger  `json:"why,omitempty"`
	Selected []Selected `json:"selected"`
	Total    int        `json:"total"`
	Files    []Trigger  `json:"files"`
}

type graph struct {
	byPath  map[string]*load.Package
	byDir   map[string]*load.Package
	embeds  map[string][]embedOwner
	edges   map[string][]string
	reverse map[string][]string
}

type embedOwner struct {
	pkg  string
	test bool
}

var cFamily = map[string]bool{
	".c": true, ".h": true, ".cc": true, ".cpp": true, ".cxx": true, ".hh": true, ".hpp": true, ".hxx": true,
	".m": true, ".s": true, ".S": true, ".sx": true, ".syso": true, ".f": true, ".F": true, ".for": true,
	".f90": true, ".swig": true, ".swigcxx": true,
}

var moduleFiles = map[string]bool{"go.mod": true, "go.sum": true, "go.work": true, "go.work.sum": true}

// Select classifies every change and returns the packages of in.Universe a full go test run could fail on because of it.
func Select(in Input) Result {
	g := build(in)
	res := Result{Total: len(in.Universe), Selected: []Selected{}, Files: []Trigger{}}
	lib := map[string]Trigger{}
	tests := map[string]Trigger{}
	for _, c := range in.Changes {
		t, testOnly := g.classify(in, c)
		res.Files = append(res.Files, t)
		switch t.Class {
		case Ignored:
		case Module, Orphan:
			res.Why = append(res.Why, t)
		case Outside:
			if !in.OutsideNone {
				res.Why = append(res.Why, t)
			}
		case Test:
			keep(tests, t.Package, t)
		default:
			if testOnly {
				keep(tests, t.Package, t)
				continue
			}
			keep(lib, t.Package, t)
			if t.Class == Cgo {
				for _, p := range in.Packages {
					if p.Cgo && p.ForTest == "" {
						keep(lib, p.ImportPath, t)
					}
				}
			}
		}
	}
	if len(res.Why) > 0 {
		res.All = true
		for _, p := range in.Universe {
			res.Selected = append(res.Selected, Selected{Package: p.ImportPath, Trigger: res.Why[0]})
		}
		return res
	}
	affected := g.dependents(lib)
	execs := g.execConsumers(in, lib)
	for _, p := range in.Universe {
		if t, ok := g.reach(p, affected, tests, execs); ok {
			res.Selected = append(res.Selected, Selected{Package: p.ImportPath, Trigger: t})
		}
	}
	return res
}

func keep(m map[string]Trigger, pkg string, t Trigger) {
	if _, ok := m[pkg]; !ok {
		m[pkg] = t
	}
}

func key(importPath string) string {
	k, _, _ := strings.Cut(importPath, " ")
	return k
}

func testRoot(p *load.Package) bool {
	return p.ForTest != "" && (key(p.ImportPath) == p.ForTest || strings.HasSuffix(p.Name, "_test")) || strings.HasSuffix(p.ImportPath, ".test")
}

func build(in Input) *graph {
	g := &graph{byPath: map[string]*load.Package{}, byDir: map[string]*load.Package{}, embeds: map[string][]embedOwner{}, edges: map[string][]string{}, reverse: map[string][]string{}}
	for _, p := range in.Packages {
		if p.Standard || testRoot(p) {
			continue
		}
		k := key(p.ImportPath)
		if p.ForTest == "" {
			g.byPath[k] = p
			if p.Dir != "" && within(in.Root, p.Dir) {
				g.byDir[p.Dir] = p
				g.embed(p)
			}
		}
		for _, q := range p.Imported {
			if !q.Standard && !slices.Contains(g.edges[k], key(q.ImportPath)) {
				g.edges[k] = append(g.edges[k], key(q.ImportPath))
				g.reverse[key(q.ImportPath)] = append(g.reverse[key(q.ImportPath)], k)
			}
		}
	}
	return g
}

func (g *graph) embed(p *load.Package) {
	add := func(files []string, test bool) {
		for _, f := range files {
			abs := filepath.Join(p.Dir, filepath.FromSlash(f))
			g.embeds[abs] = append(g.embeds[abs], embedOwner{pkg: p.ImportPath, test: test})
		}
	}
	add(p.EmbedFiles, false)
	add(p.TestEmbedFiles, true)
	add(p.XTestEmbeds, true)
}

func within(root, p string) bool {
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (g *graph) classify(in Input, c Change) (Trigger, bool) {
	rel, err := filepath.Rel(in.Root, c.Path)
	if err != nil || !within(in.Root, c.Path) {
		return Trigger{Class: Outside, File: filepath.ToSlash(c.Path)}, false
	}
	rel = filepath.ToSlash(rel)
	t := Trigger{File: rel}
	base := path.Base(rel)
	dirs := strings.Split(path.Dir(rel), "/")
	switch {
	case ignored(in.Ignore, rel):
		t.Class = Ignored
		return t, false
	case moduleFiles[base] || slices.Contains(dirs, "vendor"):
		t.Class = Module
		return t, false
	}
	if owners := g.embeds[c.Path]; len(owners) > 0 {
		t.Class, t.Package = Embed, owners[0].pkg
		return t, owners[0].test
	}
	if dot := slices.IndexFunc(dirs, func(d string) bool { return strings.HasPrefix(d, ".") && d != "." }); dot >= 0 && !slices.Contains(dirs[:dot], "testdata") {
		t.Class = Outside
		return t, false
	}
	owner := g.owner(in.Root, filepath.Dir(c.Path))
	if owner == nil {
		t.Class = Outside
		if strings.HasSuffix(base, ".go") {
			t.Class = Orphan
		}
		return t, false
	}
	t.Package = owner.ImportPath
	ext := path.Ext(base)
	data := slices.Contains(dirs, "testdata") || slices.ContainsFunc(dirs, func(d string) bool { return strings.HasPrefix(d, "_") })
	switch {
	case data:
		t.Class = Testdata
	case owner.Dir == in.Root && filepath.Dir(c.Path) != owner.Dir && ext != ".go":
		t.Class, t.Package = Outside, ""
	case ext == ".go" && filepath.Dir(c.Path) != owner.Dir:
		t.Class, t.Package = Orphan, ""
	case strings.HasSuffix(base, "_test.go"):
		t.Class = Test
	case ext == ".go" && (c.Deleted || slices.Contains(owner.GoFiles, base) || slices.Contains(owner.CgoFiles, base)):
		t.Class = Go
	case ext == ".go":
		t.Class = Constraint
	case cFamily[ext]:
		t.Class = Cgo
	default:
		t.Class = Data
	}
	return t, false
}

func (g *graph) owner(root, dir string) *load.Package {
	for {
		if p, ok := g.byDir[dir]; ok {
			return p
		}
		if dir == root || !within(root, dir) {
			return nil
		}
		dir = filepath.Dir(dir)
	}
}

func ignored(globs []string, rel string) bool {
	for _, gl := range globs {
		if prefix, ok := strings.CutSuffix(gl, "/**"); ok && (rel == prefix || strings.HasPrefix(rel, prefix+"/")) {
			return true
		}
		if ok, _ := path.Match(gl, rel); ok {
			return true
		}
		if !strings.Contains(gl, "/") {
			if ok, _ := path.Match(gl, path.Base(rel)); ok {
				return true
			}
		}
	}
	return false
}

func (g *graph) dependents(changed map[string]Trigger) map[string]Trigger {
	out := map[string]Trigger{}
	queue := make([]string, 0, len(changed))
	for k, t := range changed {
		out[key(k)] = t
		queue = append(queue, key(k))
	}
	slices.Sort(queue)
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		for _, d := range g.reverse[k] {
			if _, ok := out[d]; !ok {
				out[d] = out[k]
				queue = append(queue, d)
			}
		}
	}
	return out
}

func (g *graph) reach(p *load.Package, affected, tests map[string]Trigger, execs map[string]Trigger) (Trigger, bool) {
	if t, ok := affected[p.ImportPath]; ok {
		return t, true
	}
	if t, ok := tests[p.ImportPath]; ok {
		return t, true
	}
	for _, imp := range concat(p.TestImports, p.XTestImports) {
		if t, ok := affected[key(imp)]; ok && key(imp) != p.ImportPath {
			return t, true
		}
	}
	t, ok := execs[p.ImportPath]
	return t, ok
}

func concat(a, b []string) []string {
	return append(slices.Clone(a), b...)
}

func (g *graph) execConsumers(in Input, lib map[string]Trigger) map[string]Trigger {
	var mains []string
	for _, p := range in.Universe {
		if p.Name == "main" {
			mains = append(mains, p.ImportPath)
		}
	}
	inMain := g.closure(mains)
	var hit *Trigger
	for k, t := range lib {
		if inMain[key(k)] {
			hit = &t
			break
		}
	}
	out := map[string]Trigger{}
	if hit == nil {
		return out
	}
	spawn := map[string]Trigger{}
	for k, p := range g.byPath {
		if p.Name != "main" && !inMain[k] && slices.Contains(p.Imports, "os/exec") {
			spawn[k] = Trigger{}
		}
	}
	users := g.dependents(spawn)
	t := Trigger{Class: Exec, File: hit.File, Package: hit.Package}
	for _, p := range in.Universe {
		seeds := concat(p.TestImports, p.XTestImports)
		_, direct := users[p.ImportPath]
		if direct || slices.Contains(seeds, "os/exec") || slices.ContainsFunc(seeds, func(s string) bool { _, ok := users[key(s)]; return ok }) {
			out[p.ImportPath] = t
		}
	}
	return out
}

func (g *graph) closure(from []string) map[string]bool {
	seen := map[string]bool{}
	queue := slices.Clone(from)
	for len(queue) > 0 {
		k := queue[0]
		queue = queue[1:]
		if seen[k] {
			continue
		}
		seen[k] = true
		queue = append(queue, g.edges[k]...)
	}
	return seen
}
