// Package hotfmt reports fmt formatting that a loop repeats for nothing and fmt calls in the functions listed as hot.
package hotfmt

import (
	"go/ast"
	"slices"
	"strconv"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/hotpath"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "fmt-on-hot-path"

// Options configures the rule: Hot lists the functions where every fmt formatting call is reported, as "import/path",
// "import/path.Func" or "import/path.Type.Method".
type Options struct {
	Hot []string `yaml:"hot"`
}

var formatters = []string{"Sprintf", "Sprint", "Sprintln", "Fprintf", "Fprint", "Fprintln", "Appendf", "Append", "Appendln"}

// Rule reports fmt.Sprintf, Fprintf and Appendf with a constant format and no argument, and fmt.Sprintf("%d" or "%s", x), inside a loop, and every fmt formatting call in a hot function.
// Test and generated files are skipped; the zero value has no hot function, and Configure returns a copy with the options.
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

// Visitor reports the fmt calls of one file at a time.
func (r Rule) Visitor() shallow.Visitor { return &visitor{hot: r.hot} }

// Bodies asks for the bodies that call a fmt formatting function.
func (r Rule) Bodies(f port.File) port.Need {
	if f.Test || ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	var uses []port.Use
	for _, q := range qualifiers(shallow.ASTImports(f.AST)) {
		uses = append(uses, port.Use{Qualifier: q, Match: formatter})
	}
	return port.Need{Uses: uses}
}

func formatter(name []byte) bool { return slices.Contains(formatters, string(name)) }

type visitor struct {
	hot    hotpath.List
	t      shallow.Tree
	report port.Report
	quals  []string
	inHot  bool
}

func (v *visitor) Plan(t shallow.Tree, report port.Report) (visit, ok bool) {
	if t.Test || t.Generated() {
		return false, true
	}
	v.quals = append(v.quals[:0], qualifiers(t.Imports())...)
	if len(v.quals) == 0 || !t.Selects(v.qualifier, v.selected, nil) {
		return false, true
	}
	if !t.Full {
		return false, false
	}
	v.t, v.report, v.inHot = t, report, v.hot.Package(t.PkgPath)
	return true, true
}

func (v *visitor) Wants(t shallow.Tree, open, close uint32) bool {
	return (v.hot.Package(t.PkgPath) || hotpath.HasLoop(t, open+1, close)) && t.SelectsIn(open+1, close, v.qualifier, v.selected, nil)
}

func (v *visitor) qualifier(q []byte) bool { return slices.Contains(v.quals, string(q)) }

func (v *visitor) selected(_, sel []byte) bool { return formatter(sel) }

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
	if st.Kind[sel.X()] != vx.KindIdent {
		return
	}
	q, pos := t.Ident(sel.X())
	b, _ := t.Ident(sel.Sel())
	name := string(b)
	if !v.qualifier(q) || !formatter(b) {
		return
	}
	if msg := v.wasted(call, name); msg != "" && hotpath.InLoop(st, id) && !hotpath.Leaves(st, id) {
		if t.Resolved().IsUnresolved(sel.X()) {
			v.report(pos, "%s", msg)
		}
		return
	}
	if v.inHot {
		if fn := v.hot.Name(t, id); fn != "" && t.Resolved().IsUnresolved(sel.X()) {
			v.report(pos, "fmt.%s in the hot function %s formats through reflection on every call; build the text with strconv and append into a reused buffer", name, fn)
		}
	}
}

func (v *visitor) wasted(call vx.CallExpr, name string) string {
	at := 0
	switch name {
	case "Fprintf", "Appendf":
		at = 1
	case "Sprintf":
	default:
		return ""
	}
	args := call.Args()
	if len(args) <= at || call.Ellipsis() != vx.NoTok {
		return ""
	}
	format, ok := v.literal(args[at])
	if !ok {
		return ""
	}
	rest := len(args) - at - 1
	switch {
	case rest == 0 && !strings.Contains(format, "%"):
		instead := map[string]string{"Sprintf": "the string itself", "Fprintf": "io.WriteString", "Appendf": "append"}[name]
		return "fmt." + name + " with a constant format and no argument parses the format on every iteration; use " + instead
	case rest == 1 && name == "Sprintf" && format == "%d":
		return `fmt.Sprintf("%d") in a loop formats through reflection on every iteration; use strconv.Itoa or strconv.FormatInt`
	case rest == 1 && name == "Sprintf" && format == "%s":
		return `fmt.Sprintf("%s") in a loop formats through reflection on every iteration; use the string, or its String or Error method`
	}
	return ""
}

func (v *visitor) literal(id vx.NodeID) (string, bool) {
	st := v.t.Store
	if st.Kind[id] != vx.KindBasicLit {
		return "", false
	}
	tok := st.BasicLit(id).Tok()
	if st.TokKind[tok] != scan.String {
		return "", false
	}
	s, err := strconv.Unquote(string(v.t.Text(tok)))
	return s, err == nil
}

func qualifiers(imps []shallow.Import) []string {
	var out []string
	for _, is := range imps {
		if !is.OK || is.Path != "fmt" {
			continue
		}
		switch {
		case is.Name == nil:
			out = append(out, "fmt")
		case string(is.Name) != "_" && string(is.Name) != ".":
			out = append(out, string(is.Name))
		}
	}
	return out
}
