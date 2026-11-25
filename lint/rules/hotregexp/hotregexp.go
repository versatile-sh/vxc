// Package hotregexp reports regular expressions compiled in a loop and regexp work in the functions listed as hot.
package hotregexp

import (
	"go/ast"
	"slices"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/hotpath"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "regexp-on-hot-path"

// Options configures the rule: Hot lists the functions where every regexp call is reported, as "import/path",
// "import/path.Func" or "import/path.Type.Method".
type Options struct {
	Hot []string `yaml:"hot"`
}

var compilers = []string{"Compile", "MustCompile", "CompilePOSIX", "MustCompilePOSIX", "Match", "MatchString", "MatchReader"}

// Rule reports regexp.Compile, MustCompile, Match, MatchString and their kin with a constant pattern inside a loop, and every regexp call in a hot function.
// A hot function also reports methods of a package-level regexp of its file; tests are skipped and the zero value has no hot function.
type Rule struct{ hot hotpath.List }

// Configure returns a copy of the rule with the options applied, or an error for an empty hot entry.
func (r Rule) Configure(o Options) (Rule, error) {
	l, err := hotpath.NewList(o.Hot)
	if err != nil {
		return r, err
	}
	r.hot = l
	return r, nil
}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// SilentOnGenerated reports that Check finds nothing in a generated file.
func (Rule) SilentOnGenerated() bool { return true }

// Check runs the rule on one file.
func (r Rule) Check(f port.File, report port.Report) { r.CheckStore(shallow.FromAST(f), report) }

// CheckStore runs the rule on one file alone; the engine plans it with the other node rules instead.
func (r Rule) CheckStore(t shallow.Tree, report port.Report) bool {
	return shallow.RunNodes(r, t, report)
}

var kinds = shallow.Kinds(vx.KindCallExpr)

// Kinds is the node kinds the rule reads.
func (Rule) Kinds() shallow.KindSet { return kinds }

// Visitor reports the regexp calls of one file at a time.
func (r Rule) Visitor() shallow.Visitor { return &visitor{hot: r.hot, vars: map[string]bool{}} }

// Bodies asks for every body of a package with a hot function, and otherwise for the bodies that call the regexp package.
func (r Rule) Bodies(f port.File) port.Need {
	if f.Test || ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	if r.hot.Package(f.PkgPath) {
		return port.Need{All: true}
	}
	var uses []port.Use
	for _, q := range qualifiers(shallow.ASTImports(f.AST)) {
		uses = append(uses, port.Use{Qualifier: q, Match: compiler})
	}
	return port.Need{Uses: uses}
}

func compiler(name []byte) bool { return slices.Contains(compilers, string(name)) }

type visitor struct {
	hot    hotpath.List
	t      shallow.Tree
	report port.Report
	quals  []string
	vars   map[string]bool
	inHot  bool
}

func (v *visitor) Plan(t shallow.Tree, report port.Report) (visit, ok bool) {
	if t.Test || t.Generated() {
		return false, true
	}
	v.quals = append(v.quals[:0], qualifiers(t.Imports())...)
	v.inHot = v.hot.Package(t.PkgPath)
	if len(v.quals) == 0 && !v.inHot {
		return false, true
	}
	if !v.inHot && !t.Selects(v.qualifier, v.selected, nil) {
		return false, true
	}
	if !t.Full {
		return false, false
	}
	v.t, v.report = t, report
	clear(v.vars)
	if v.inHot {
		v.regexpVars()
	}
	return true, true
}

func (v *visitor) Wants(t shallow.Tree, open, close uint32) bool {
	return v.inHot || hotpath.HasLoop(t, open+1, close) && t.SelectsIn(open+1, close, v.qualifier, v.selected, nil)
}

func (v *visitor) qualifier(q []byte) bool { return slices.Contains(v.quals, string(q)) }

func (v *visitor) selected(_, sel []byte) bool { return compiler(sel) }

func (v *visitor) Visit(id vx.NodeID) {
	t, st := v.t, v.t.Store
	if st.Kind[id] != vx.KindCallExpr {
		return
	}
	call := st.CallExpr(id)
	fun := call.Fun()
	if st.Kind[fun] != vx.KindSelectorExpr {
		return
	}
	sel := st.SelectorExpr(fun)
	x := sel.X()
	name, _ := t.Ident(sel.Sel())
	if st.Kind[x] == vx.KindIdent {
		q, pos := t.Ident(x)
		if v.qualifier(q) && t.Resolved().IsUnresolved(x) {
			args := call.Args()
			if compiler(name) && len(args) > 0 && constant(t, args[0]) && hotpath.InLoop(st, id) && !hotpath.Leaves(st, id) {
				v.report(pos, "regexp.%s in a loop compiles the same constant pattern on every iteration; compile it once, outside the loop", name)
				return
			}
			if fn := v.hotName(id); fn != "" {
				v.report(pos, "regexp.%s in the hot function %s; compile once and gate the match with a byte or prefix check", name, fn)
			}
			return
		}
	}
	if !v.inHot || !v.regexpValue(x) {
		return
	}
	if fn := v.hotName(id); fn != "" {
		v.report(hotpath.Start(t, x), "%s on a package-level regexp in the hot function %s; gate it with a byte or prefix check, or match the bytes by hand", name, fn)
	}
}

func (v *visitor) hotName(id vx.NodeID) string {
	if !v.inHot {
		return ""
	}
	return v.hot.Name(v.t, id)
}

func (v *visitor) regexpValue(x vx.NodeID) bool {
	t, st := v.t, v.t.Store
	if st.Kind[x] == vx.KindCallExpr && len(st.CallExpr(x).Args()) == 0 {
		x = st.CallExpr(x).Fun()
	}
	if st.Kind[x] != vx.KindIdent {
		return false
	}
	name, _ := t.Ident(x)
	return v.vars[string(name)]
}

func (v *visitor) regexpVars() {
	t, st := v.t, v.t.Store
	for _, d := range st.Root(1).Decls() {
		if st.Kind[d] != vx.KindGenDecl {
			continue
		}
		for _, spec := range st.GenDecl(d).Specs() {
			if st.Kind[spec] != vx.KindValueSpec {
				continue
			}
			vs := st.ValueSpec(spec)
			uses := false
			for _, val := range vs.Values() {
				st.Walk(val, func(n vx.NodeID) bool {
					if st.Kind[n] == vx.KindSelectorExpr && st.Kind[st.SelectorExpr(n).X()] == vx.KindIdent {
						q, _ := t.Ident(st.SelectorExpr(n).X())
						uses = uses || v.qualifier(q)
					}
					return !uses
				}, nil)
			}
			if !uses {
				continue
			}
			for _, n := range vs.Names() {
				name, _ := t.Ident(n)
				v.vars[string(name)] = true
			}
		}
	}
}

func constant(t shallow.Tree, id vx.NodeID) bool {
	st := t.Store
	switch st.Kind[id] {
	case vx.KindBasicLit:
		return st.TokKind[st.BasicLit(id).Tok()] == scan.String
	case vx.KindParenExpr:
		return constant(t, st.ParenExpr(id).X())
	case vx.KindBinaryExpr:
		b := st.BinaryExpr(id)
		return st.TokKind[b.Tok()] == scan.Add && constant(t, b.X()) && constant(t, b.Y())
	}
	return false
}

func qualifiers(imps []shallow.Import) []string {
	var out []string
	for _, is := range imps {
		if !is.OK || is.Path != "regexp" {
			continue
		}
		switch {
		case is.Name == nil:
			out = append(out, "regexp")
		case string(is.Name) != "_" && string(is.Name) != ".":
			out = append(out, string(is.Name))
		}
	}
	return out
}
