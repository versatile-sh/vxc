// Package forbidcall is forbidigo (Apache-2.0, see NOTICE) with the shared config's patterns and exclusions, as a syntax rule.
// It resolves a selector's package through the file's imports where forbidigo uses the type checker.
package forbidcall

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"path"
	"regexp"
	"regexp/syntax"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/module"
	"github.com/versatile-sh/vxc/parser/semantic"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "forbid-call"

// Pattern is a regular expression tested on the qualified name, such as fmt.Println, and the reason it is forbidden.
type Pattern struct {
	Match   string `yaml:"match"`
	Message string `yaml:"message"`
}

// Options configures the rule (nil keeps the default): Patterns replace the list, ExcludeDirs and ExcludeFiles allow the calls
// there (generated files always), and Tests (default true) checks _test.go files as golangci-lint's run.tests does.
type Options struct {
	Patterns     []Pattern `yaml:"patterns"`
	ExcludeDirs  []string  `yaml:"exclude-dirs"`
	ExcludeFiles []string  `yaml:"exclude-files"`
	Tests        *bool     `yaml:"tests"`
}

type compiled struct {
	re     *regexp.Regexp
	msg    string
	prefix []byte
}

func compile(expr, msg string) (compiled, error) {
	re, err := regexp.Compile(expr)
	if err != nil {
		return compiled{}, err
	}
	c := compiled{re: re, msg: msg}
	if tree, err := syntax.Parse(expr, syntax.Perl); err == nil {
		if note := comment(tree); note != "" {
			c.msg = note
		}
	}
	if prefix, _ := re.LiteralPrefix(); prefix != "" && anchored(expr) {
		c.prefix = []byte(prefix)
	}
	return c, nil
}

func comment(re *syntax.Regexp) string {
	for _, sub := range re.Sub {
		if s := sub.String(); strings.HasPrefix(s, "#") {
			return strings.TrimSpace(strings.TrimPrefix(s, "#"))
		}
		if note := comment(sub); note != "" {
			return note
		}
	}
	return ""
}

func anchored(expr string) bool {
	tree, err := syntax.Parse(expr, syntax.Perl)
	if err != nil {
		return false
	}
	if tree.Op == syntax.OpConcat && len(tree.Sub) > 0 {
		tree = tree.Sub[0]
	}
	return tree.Op == syntax.OpBeginText
}

func (c compiled) matches(name []byte) bool {
	return (c.prefix == nil || bytes.HasPrefix(name, c.prefix)) && c.re.Match(name)
}

type settings struct {
	patterns []compiled
	dirs     []string
	files    []string
	tests    bool
}

var defaults = sync.OnceValue(func() *settings {
	return &settings{
		patterns: []compiled{
			mustCompile(`^fmt\.Print.*$`, "write through an injected writer or logger"),
			mustCompile(`^context\.(Background|TODO)$`, "inherit the caller context"),
		},
		dirs:  []string{"app", "cmd"},
		files: []string{"main.go"},
		tests: true,
	}
})

func mustCompile(expr, msg string) compiled {
	c, err := compile(expr, msg)
	if err != nil {
		panic(err)
	}
	return c
}

func versionDir(base string) bool {
	if len(base) < 2 || base[0] != 'v' {
		return false
	}
	for i := 1; i < len(base); i++ {
		if base[i] < '0' || base[i] > '9' {
			return false
		}
	}
	return true
}

// Rule reports uses of fmt.Print*, context.Background and context.TODO outside app/, cmd/ and main.go, test files included unless `tests: false`.
// The zero value uses those defaults; Configure returns a copy with other options.
type Rule struct{ cfg *settings }

// Configure returns a copy of the rule with the options applied, or an error naming the pattern that does not compile.
func (r Rule) Configure(o Options) (Rule, error) {
	s := *defaults()
	if o.Patterns != nil {
		s.patterns = make([]compiled, 0, len(o.Patterns))
		for _, p := range o.Patterns {
			c, err := compile(p.Match, p.Message)
			if err != nil {
				return r, fmt.Errorf("pattern %q: %w", p.Match, err)
			}
			s.patterns = append(s.patterns, c)
		}
	}
	if o.ExcludeDirs != nil {
		s.dirs = o.ExcludeDirs
	}
	if o.ExcludeFiles != nil {
		s.files = o.ExcludeFiles
	}
	if o.Tests != nil {
		s.tests = *o.Tests
	}
	r.cfg = &s
	return r, nil
}

func (r Rule) settings() *settings {
	if r.cfg != nil {
		return r.cfg
	}
	return defaults()
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file. A name declared in the file shadows an import; only identifiers brought in by a dot
// import are matched bare.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on one file alone; the engine plans it with the other node rules instead.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	return shallow.RunNodes(r, t, report)
}

var kinds = shallow.Kinds(vx.KindSelectorExpr, vx.KindIdent)

// Kinds is the node kinds the rule reads.
func (Rule) Kinds() shallow.KindSet { return kinds }

// Visitor reports the selectors and dot-imported names a pattern matches on Full trees, asking for the bodies when the
// tokens may hold one.
func (r Rule) Visitor() shallow.Visitor { return &visitor{s: r.settings(), names: map[string]string{}} }

type visitor struct {
	s      *settings
	names  map[string]string
	dots   []string
	buf    []byte
	t      shallow.Tree
	info   *semantic.Info
	report port.Report
}

func (v *visitor) Plan(t shallow.Tree, report port.Report) (visit, ok bool) {
	if !applies(t.File, t.Generated(), v.s) {
		return false, true
	}
	clear(v.names)
	v.dots = imports(v.names, v.dots[:0], t.Imports())
	for q, pkg := range v.names {
		if !relevant(v.s.patterns, pkg) {
			delete(v.names, q)
		}
	}
	v.dots = slices.DeleteFunc(v.dots, func(pkg string) bool { return !relevant(v.s.patterns, pkg) })
	if len(v.names) == 0 && len(v.dots) == 0 || !v.possible(t) {
		return false, true
	}
	if !t.Full {
		return false, false
	}
	if t.Test && wholeFileExample(t) {
		return false, true
	}
	v.t, v.info, v.report = t, t.Resolved(), report
	return true, true
}

func (v *visitor) Visit(id vx.NodeID) {
	t, st := v.t, v.t.Store
	switch st.Kind[id] {
	case vx.KindSelectorExpr:
		sel := st.SelectorExpr(id)
		if st.Kind[sel.X()] != vx.KindIdent {
			return
		}
		x, pos := t.Ident(sel.X())
		pkg, ok := v.names[string(x)]
		if !ok {
			return
		}
		name, _ := t.Ident(sel.Sel())
		if v.qualified(pkg, name) && v.info.IsUnresolved(sel.X()) && reached(t, id) {
			v.emit(pos, string(x)+"."+string(name))
		}
	case vx.KindIdent:
		if len(v.dots) == 0 {
			return
		}
		name, pos := t.Ident(id)
		checked, live := false, false
		for _, pkg := range v.dots {
			if !v.qualified(pkg, name) {
				continue
			}
			if !checked {
				checked, live = true, v.info.IsUnresolved(id) && st.Kind[st.Parent(id)] != vx.KindSelectorExpr && reached(t, id)
			}
			if !live {
				return
			}
			v.emit(pos, string(name))
		}
	}
}

func (v *visitor) qualified(pkg string, name []byte) bool {
	return forbidden(&v.buf, v.s.patterns, pkg, name)
}

func (v *visitor) emit(pos token.Pos, src string) {
	for _, p := range v.s.patterns {
		if !p.matches(v.buf) {
			continue
		}
		if p.msg == "" {
			v.report(pos, "use of `%s` forbidden by pattern `%s`", src, p.re.String())
		} else {
			v.report(pos, "use of `%s` forbidden because %q", src, p.msg)
		}
	}
}

func (v *visitor) possible(t shallow.Tree) bool {
	var bare func([]byte) bool
	if len(v.dots) > 0 {
		bare = v.bare
	}
	return t.Selects(v.qualifier, v.selected, bare)
}

func (v *visitor) Wants(t shallow.Tree, open, close uint32) bool {
	var bare func([]byte) bool
	if len(v.dots) > 0 {
		bare = v.bare
	}
	return t.SelectsIn(open+1, close, v.qualifier, v.selected, bare)
}

func (v *visitor) qualifier(q []byte) bool {
	_, ok := v.names[string(q)]
	return ok
}

func (v *visitor) selected(q, sel []byte) bool {
	return forbidden(&v.buf, v.s.patterns, v.names[string(q)], sel)
}

func (v *visitor) bare(id []byte) bool {
	for _, pkg := range v.dots {
		if forbidden(&v.buf, v.s.patterns, pkg, id) {
			return true
		}
	}
	return false
}

func reached(t shallow.Tree, id vx.NodeID) bool {
	st := t.Store
	for c := id; c > 1; {
		p := st.Parent(c)
		switch st.Kind[p] {
		case vx.KindFuncDecl:
			fn := st.FuncDecl(p)
			if fn.Type() != c && fn.Body() != c {
				return false
			}
			if name, _ := t.Ident(fn.Name()); t.Test && fn.Recv() == 0 && strings.HasPrefix(string(name), "Example") {
				return false
			}
		case vx.KindValueSpec:
			vs := st.ValueSpec(p)
			if vs.Type() != c && !slices.Contains(vs.Values(), c) {
				return false
			}
		case vx.KindImportSpec:
			return false
		case vx.KindTypeSpec:
			if ts := st.TypeSpec(p); ts.TypeParams() != c && ts.Type() != c {
				return false
			}
		case vx.KindField:
			if st.Field(p).Type() != c {
				return false
			}
		case vx.KindSelectorExpr:
			if sel := st.SelectorExpr(p); sel.X() != c || st.Kind[c] == vx.KindIdent {
				return false
			}
		}
		c = p
	}
	return true
}

func wholeFileExample(t shallow.Tree) bool {
	st := t.Store
	decls := st.Root(1).Decls()
	if len(decls) < 2 {
		return false
	}
	examples := 0
	for _, d := range decls {
		if st.Kind[d] != vx.KindFuncDecl || st.FuncDecl(d).Recv() != 0 {
			continue
		}
		name, _ := t.Ident(st.FuncDecl(d).Name())
		switch {
		case strings.HasPrefix(string(name), "Test"), strings.HasPrefix(string(name), "Benchmark"):
			return false
		case strings.HasPrefix(string(name), "Example"):
			examples++
		}
	}
	return examples == 1
}

// Bodies asks for the bodies that use a name a pattern could match, through a named or dot import.
func (r Rule) Bodies(f port.File) port.Need {
	s := r.settings()
	if !applies(f, ast.IsGenerated(f.AST), s) {
		return port.Need{}
	}
	names := map[string]string{}
	dots := imports(names, nil, shallow.ASTImports(f.AST))
	var buf []byte
	var uses []port.Use
	for name, pkg := range names {
		uses = append(uses, port.Use{Qualifier: name, Match: func(sel []byte) bool { return forbidden(&buf, s.patterns, pkg, sel) }})
	}
	for _, pkg := range dots {
		uses = append(uses, port.Use{Match: func(id []byte) bool { return forbidden(&buf, s.patterns, pkg, id) }})
	}
	return port.Need{Uses: uses}
}

func applies(f port.File, generated bool, s *settings) bool {
	return (s.tests || !f.Test) && !generated && !module.HasDir(f, s.dirs...) && !slices.Contains(s.files, path.Base(strings.ReplaceAll(f.Path, `\`, "/")))
}

func forbidden(buf *[]byte, patterns []compiled, pkg string, name []byte) bool {
	*buf = append(append(append((*buf)[:0], pkg...), '.'), name...)
	for _, p := range patterns {
		if p.matches(*buf) {
			return true
		}
	}
	return false
}

func imports(names map[string]string, dots []string, imps []shallow.Import) []string {
	for _, is := range imps {
		if !is.OK {
			continue
		}
		pkg := pkgName(is.Path)
		switch {
		case is.Name == nil:
			names[pkg] = pkg
		case string(is.Name) == ".":
			dots = append(dots, pkg)
		case string(is.Name) != "_":
			names[string(is.Name)] = pkg
		}
	}
	return dots
}

func pkgName(importPath string) string {
	base := path.Base(importPath)
	if dir := path.Dir(importPath); dir != "." && versionDir(base) {
		return path.Base(dir)
	}
	return base
}

func relevant(patterns []compiled, pkg string) bool {
	for _, p := range patterns {
		if len(p.prefix) == 0 || compatible(pkg, p.prefix) {
			return true
		}
	}
	return false
}

func compatible(pkg string, lit []byte) bool {
	for i, c := range lit {
		switch {
		case i < len(pkg):
			if pkg[i] != c {
				return false
			}
		case i == len(pkg):
			if c != '.' {
				return false
			}
		default:
			return true
		}
	}
	return true
}
