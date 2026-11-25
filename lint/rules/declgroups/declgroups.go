// Package declgroups is the grouper linter of golangci-lint as a per-file syntax rule: how top-level import, const, type and var declarations are grouped.
package declgroups

import (
	"bytes"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "decl-groups"

// Related is the text of the finding that marks one more declaration of a reported group.
// It is the text golangci-lint prints, so the finding sorts right after its main finding as port.Finding.IsRelated says.
const Related = "grouper(related information): found here"

// Options turns each check on; every one is off by default, as in golangci-lint's grouper.
type Options struct {
	ImportSingle   bool `yaml:"import-require-single-import,omitempty"`
	ImportGrouping bool `yaml:"import-require-grouping,omitempty"`
	ConstSingle    bool `yaml:"const-require-single-const,omitempty"`
	ConstGrouping  bool `yaml:"const-require-grouping,omitempty"`
	TypeSingle     bool `yaml:"type-require-single-type,omitempty"`
	TypeGrouping   bool `yaml:"type-require-grouping,omitempty"`
	VarSingle      bool `yaml:"var-require-single-var,omitempty"`
	VarGrouping    bool `yaml:"var-require-grouping,omitempty"`
}

type kind struct {
	tok      scan.Kind
	word     string
	global   string
	single   func(Options) bool
	grouping func(Options) bool
}

var kinds = [...]kind{
	{scan.Import, "import", "", func(o Options) bool { return o.ImportSingle }, func(o Options) bool { return o.ImportGrouping }},
	{scan.Const, "const", "global ", func(o Options) bool { return o.ConstSingle }, func(o Options) bool { return o.ConstGrouping }},
	{scan.Type, "type", "global ", func(o Options) bool { return o.TypeSingle }, func(o Options) bool { return o.TypeGrouping }},
	{scan.Var, "var", "global ", func(o Options) bool { return o.VarSingle }, func(o Options) bool { return o.VarGrouping }},
}

// Rule reports top-level import, const, type and var declarations that a file repeats or leaves ungrouped, one check per option, all off by default.
// Each check is its own option and none is on by default; every declaration after the reported one gets a Related finding.
type Rule struct {
	port.NoBodies
	o Options
}

// Configure returns a copy of the rule with the options applied.
func (r Rule) Configure(o Options) Rule {
	r.o = o
	return r
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file; generated files are skipped, as golangci-lint's generated "strict" exclusion does.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs Check on the node store.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	if t.Generated() {
		return true
	}
	w := &walk{t: t, decls: t.Store.Root(1).Decls(), report: report}
	for i := range kinds {
		k := &kinds[i]
		if k.single(r.o) {
			w.single(k)
		}
		if k.grouping(r.o) {
			w.grouping(k)
		}
	}
	return true
}

type walk struct {
	t      shallow.Tree
	decls  []vx.NodeID
	files  lineFiles
	read   bool
	report port.Report
}

func (w *walk) is(d vx.NodeID, k *kind) bool {
	return w.t.Store.Kind[d] == vx.KindGenDecl && w.t.Store.TokKind[w.t.Store.GenDecl(d).Tok()] == k.tok
}

func (w *walk) pos(d vx.NodeID) token.Pos { return w.t.Tok(w.t.Store.GenDecl(d).Tok()) }

func (w *walk) related(main token.Pos, d vx.NodeID) {
	pos := w.pos(d)
	if !w.read {
		w.files, w.read = lineDirectives(w.t), true
	}
	if w.files.at(pos, w.t.Path) != w.files.at(main, w.t.Path) {
		pos = main
	}
	w.report(pos, Related)
}

func (w *walk) single(k *kind) {
	n := 0
	for _, d := range w.decls {
		if w.is(d, k) {
			n++
		}
	}
	if n < 2 {
		return
	}
	seen := 0
	var main token.Pos
	for _, d := range w.decls {
		if !w.is(d, k) {
			continue
		}
		seen++
		switch {
		case seen == 2:
			main = w.pos(d)
			w.report(main, "should only use a single %s'%s' declaration, %d found", k.global, k.word, n)
		case seen > 2:
			w.related(main, d)
		}
	}
}

func (w *walk) grouping(k *kind) {
	var main token.Pos
	for _, d := range w.decls {
		if !w.is(d, k) || w.t.Store.GenDecl(d).Lparen() != vx.NoTok {
			continue
		}
		if main == token.NoPos {
			main = w.pos(d)
			w.report(main, "should only use grouped %s'%s' declarations", k.global, k.word)
			continue
		}
		w.related(main, d)
	}
}

type directive struct {
	pos  token.Pos
	file string
}

type lineFiles []directive

func lineDirectives(t shallow.Tree) lineFiles {
	src := t.Src
	marker := []byte("//line ")
	var out lineFiles
	for off := 0; off < len(src); {
		i := bytes.Index(src[off:], marker)
		if i < 0 {
			break
		}
		start := off + i
		off = start + len(marker)
		if start > 0 && src[start-1] != '\n' {
			continue
		}
		end := bytes.IndexByte(src[off:], '\n')
		if end < 0 {
			end = len(src) - off
		}
		out = append(out, directive{t.Base + token.Pos(start), reported(t.Path, directiveFile(string(bytes.TrimRight(src[off:off+end], "\r"))))})
		off += end
	}
	return out
}

func directiveFile(text string) string {
	text = strings.TrimSpace(text)
	for range 2 {
		i := strings.LastIndexByte(text, ':')
		if i < 0 {
			break
		}
		if _, err := strconv.Atoi(text[i+1:]); err != nil {
			break
		}
		text = text[:i]
	}
	return text
}

func reported(own, name string) string {
	switch {
	case name == "":
		return own
	case filepath.IsAbs(name):
		return name
	}
	return filepath.Join(filepath.Dir(own), name)
}

func (l lineFiles) at(pos token.Pos, own string) string {
	name := own
	for _, d := range l {
		if d.pos > pos {
			break
		}
		name = d.file
	}
	return name
}
