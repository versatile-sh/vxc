// Package sliceremove reports a slice that loses one element per loop iteration, a quadratic copy of its tail.
package sliceremove

import (
	"bytes"
	"go/ast"
	"slices"
	"strings"

	"github.com/versatile-sh/vxc/kit/port"
	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/lint/rules/internal/hotpath"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// Name is the rule name used in findings and in rule selection.
const Name = "slice-remove-in-loop"

const message = "removing one element per loop iteration copies the rest of the slice each time (quadratic); collect what to drop and compact once with slices.DeleteFunc"

// Rule reports s = append(s[:i], s[j:]...), s = slices.Delete(s, ...) and s = removeX(s, ...) inside a loop that goes on after the removal.
// removeX is a same-file function named remove* or delete* that takes and returns the slice; tests and loop-local slices are skipped.
type Rule struct{}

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

var kinds = shallow.Kinds(vx.KindAssignStmt)

// Kinds is the node kinds the rule reads.
func (Rule) Kinds() shallow.KindSet { return kinds }

// Visitor reports the removals of one file at a time.
func (Rule) Visitor() shallow.Visitor { return &visitor{removers: map[string]bool{}} }

// Bodies asks for the bodies that call append, slices.Delete or a remover of the file.
func (Rule) Bodies(f port.File) port.Need {
	if f.Test || ast.IsGenerated(f.AST) {
		return port.Need{}
	}
	names := astRemovers(f.AST)
	uses := []port.Use{{Match: func(name []byte) bool { return string(name) == "append" || slices.Contains(names, string(name)) }}}
	for _, q := range qualifiers(shallow.ASTImports(f.AST)) {
		uses = append(uses, port.Use{Qualifier: q, Match: func(name []byte) bool { return string(name) == "Delete" }})
	}
	return port.Need{Uses: uses}
}

type visitor struct {
	t        shallow.Tree
	report   port.Report
	slices   []string
	removers map[string]bool
}

func (v *visitor) Plan(t shallow.Tree, report port.Report) (visit, ok bool) {
	if t.Test || t.Generated() {
		return false, true
	}
	v.slices = append(v.slices[:0], qualifiers(t.Imports())...)
	clear(v.removers)
	removers(t, v.removers)
	if !t.Selects(v.qualifier, v.selected, v.bare) {
		return false, true
	}
	if !t.Full {
		return false, false
	}
	v.t, v.report = t, report
	return true, true
}

func (v *visitor) Wants(t shallow.Tree, open, close uint32) bool {
	if !hotpath.HasLoop(t, open+1, close) {
		return false
	}
	if t.SelectsIn(open+1, close, v.qualifier, v.selected, v.remover) {
		return true
	}
	return hotpath.HasToken(t, open+1, close, scan.Ellipsis) && t.SelectsIn(open+1, close, nil, nil, isAppend)
}

func (v *visitor) qualifier(q []byte) bool {
	for _, s := range v.slices {
		if string(q) == s {
			return true
		}
	}
	return false
}

func (v *visitor) selected(_, sel []byte) bool { return string(sel) == "Delete" }

func (v *visitor) bare(name []byte) bool { return isAppend(name) || v.remover(name) }

func (v *visitor) remover(name []byte) bool { return v.removers[string(name)] }

func isAppend(name []byte) bool { return string(name) == "append" }

func (v *visitor) Visit(id vx.NodeID) {
	t, st := v.t, v.t.Store
	if st.Kind[id] != vx.KindAssignStmt {
		return
	}
	as := st.AssignStmt(id)
	lhs, rhs := as.Lhs(), as.Rhs()
	if len(lhs) != 1 || len(rhs) != 1 || st.TokKind[as.Tok()] != scan.Assign || st.Kind[rhs[0]] != vx.KindCallExpr {
		return
	}
	x := lhs[0]
	if !v.removal(x, rhs[0]) || !hotpath.InLoop(st, id) || v.local(x, id) || hotpath.Leaves(st, id) {
		return
	}
	v.report(hotpath.Start(t, x), message)
}

func (v *visitor) removal(x, call vx.NodeID) bool {
	t, st := v.t, v.t.Store
	c := st.CallExpr(call)
	args := c.Args()
	if len(args) == 0 {
		return false
	}
	switch fun := c.Fun(); st.Kind[fun] {
	case vx.KindIdent:
		name, _ := t.Ident(fun)
		if string(name) == "append" {
			return len(args) == 2 && c.Ellipsis() != vx.NoTok && v.cut(x, args[0], args[1]) && t.Resolved().IsUnresolved(fun)
		}
		return v.removers[string(name)] && hotpath.Same(t, args[0], x)
	case vx.KindSelectorExpr:
		sel := st.SelectorExpr(fun)
		if st.Kind[sel.X()] != vx.KindIdent {
			return false
		}
		q, _ := t.Ident(sel.X())
		name, _ := t.Ident(sel.Sel())
		return string(name) == "Delete" && v.qualifier(q) && t.Resolved().IsUnresolved(sel.X()) && hotpath.Same(t, args[0], x)
	}
	return false
}

func (v *visitor) cut(x, head, tail vx.NodeID) bool {
	t, st := v.t, v.t.Store
	if st.Kind[head] != vx.KindSliceExpr || st.Kind[tail] != vx.KindSliceExpr {
		return false
	}
	h, tl := st.SliceExpr(head), st.SliceExpr(tail)
	return h.High() != 0 && h.Slice3() == 0 && tl.Low() != 0 && tl.High() == 0 && hotpath.Same(t, h.X(), x) && hotpath.Same(t, tl.X(), x)
}

func (v *visitor) local(x, id vx.NodeID) bool {
	t, st := v.t, v.t.Store
	if st.Kind[x] != vx.KindIdent {
		return false
	}
	name, _ := t.Ident(x)
	loop, part := hotpath.Iteration(st, id)
	if st.Kind[loop] == vx.KindRangeStmt {
		if rs := st.RangeStmt(loop); rs.TokPos() != vx.NoTok && st.TokKind[rs.TokPos()] == scan.Define && declares(t, []vx.NodeID{rs.Key(), rs.Value()}, name) {
			return true
		}
	}
	found := false
	st.Walk(part, func(n vx.NodeID) bool {
		switch st.Kind[n] {
		case vx.KindFuncLit:
			return false
		case vx.KindAssignStmt:
			if as := st.AssignStmt(n); st.TokKind[as.Tok()] == scan.Define {
				found = found || declares(t, as.Lhs(), name)
			}
		case vx.KindRangeStmt:
			if rs := st.RangeStmt(n); rs.TokPos() != vx.NoTok && st.TokKind[rs.TokPos()] == scan.Define {
				found = found || declares(t, []vx.NodeID{rs.Key(), rs.Value()}, name)
			}
		case vx.KindValueSpec:
			found = found || declares(t, st.ValueSpec(n).Names(), name)
		}
		return !found
	}, nil)
	return found
}

func declares(t shallow.Tree, ids []vx.NodeID, name []byte) bool {
	for _, id := range ids {
		if id != 0 && id != ^vx.NodeID(0) && t.Store.Kind[id] == vx.KindIdent {
			if n, _ := t.Ident(id); bytes.Equal(n, name) {
				return true
			}
		}
	}
	return false
}

func qualifiers(imps []shallow.Import) []string {
	var out []string
	for _, is := range imps {
		if !is.OK || is.Path != "slices" {
			continue
		}
		switch {
		case is.Name == nil:
			out = append(out, "slices")
		case string(is.Name) != "_" && string(is.Name) != ".":
			out = append(out, string(is.Name))
		}
	}
	return out
}

func removers(t shallow.Tree, into map[string]bool) {
	st := t.Store
	for _, d := range st.Root(1).Decls() {
		if st.Kind[d] != vx.KindFuncDecl || st.FuncDecl(d).Recv() != 0 {
			continue
		}
		fn := st.FuncDecl(d)
		name, _ := t.Ident(fn.Name())
		if remover(string(name)) && sliceInOut(t, fn.Type()) {
			into[string(name)] = true
		}
	}
}

func astRemovers(f *ast.File) []string {
	var out []string
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || !remover(fn.Name.Name) || fn.Type.Params == nil || len(fn.Type.Params.List) == 0 || fn.Type.Results == nil || len(fn.Type.Results.List) != 1 {
			continue
		}
		in, ok1 := fn.Type.Params.List[0].Type.(*ast.ArrayType)
		out1, ok2 := fn.Type.Results.List[0].Type.(*ast.ArrayType)
		if ok1 && ok2 && in.Len == nil && out1.Len == nil {
			out = append(out, fn.Name.Name)
		}
	}
	return out
}

func remover(name string) bool {
	for _, p := range []string{"remove", "Remove", "delete", "Delete"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func sliceInOut(t shallow.Tree, typ vx.NodeID) bool {
	st := t.Store
	ft := st.FuncType(typ)
	if ft.Params() == 0 || ft.Results() == 0 {
		return false
	}
	params, results := st.FieldList(ft.Params()).List(), st.FieldList(ft.Results()).List()
	if len(params) == 0 || len(results) != 1 || len(st.Field(results[0]).Names()) > 1 {
		return false
	}
	in, out := st.Field(params[0]).Type(), st.Field(results[0]).Type()
	if st.Kind[in] != vx.KindArrayType || st.Kind[out] != vx.KindArrayType || st.ArrayType(in).Len() != 0 || st.ArrayType(out).Len() != 0 {
		return false
	}
	return bytes.Equal(typeText(t, st.ArrayType(in).Elt()), typeText(t, st.ArrayType(out).Elt()))
}

func typeText(t shallow.Tree, id vx.NodeID) []byte {
	st := t.Store
	switch st.Kind[id] {
	case vx.KindIdent:
		name, _ := t.Ident(id)
		return name
	case vx.KindStarExpr:
		return append([]byte{'*'}, typeText(t, st.StarExpr(id).X())...)
	case vx.KindSelectorExpr:
		sel := st.SelectorExpr(id)
		name, _ := t.Ident(sel.Sel())
		return append(append(typeText(t, sel.X()), '.'), name...)
	}
	return []byte{0, byte(id), byte(id >> 8), byte(id >> 16), byte(id >> 24)}
}
