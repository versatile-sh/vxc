// Package hotpath tells the perf rules where code runs often: inside a loop body, or in a function the configuration lists as hot.
package hotpath

import (
	"errors"
	"go/token"
	"strings"

	"github.com/versatile-sh/vxc/lint/golang/shallow"
	"github.com/versatile-sh/vxc/parser/scan"

	vx "github.com/versatile-sh/vxc/parser/ast"
)

// InLoop reports whether node id runs on every iteration of a for or range loop of its own function: in the body, the
// condition or the post statement, not in a function literal declared there.
func InLoop(st *vx.File, id vx.NodeID) bool {
	loop, _ := Iteration(st, id)
	return loop != 0
}

// HasLoop reports whether the tokens from open, inclusive, to close, exclusive, hold the for keyword.
func HasLoop(t shallow.Tree, open, close uint32) bool { return HasToken(t, open, close, scan.For) }

// HasToken reports whether the tokens from open, inclusive, to close, exclusive, hold one of kind k.
func HasToken(t shallow.Tree, open, close uint32, k scan.Kind) bool {
	kinds := t.Store.TokKind
	for tok := open; tok < close && int(tok) < len(kinds); tok++ {
		if kinds[tok] == k {
			return true
		}
	}
	return false
}

// Iteration returns the innermost loop that runs node id on every iteration and the part of it that holds id, or zeros.
func Iteration(st *vx.File, id vx.NodeID) (loop, part vx.NodeID) {
	for c := id; c > 1; {
		p := st.Parent(c)
		switch st.Kind[p] {
		case vx.KindForStmt:
			if st.ForStmt(p).Init() != c {
				return p, c
			}
		case vx.KindRangeStmt:
			if st.RangeStmt(p).Body() == c {
				return p, c
			}
		case vx.KindFuncLit, vx.KindFuncDecl:
			return 0, 0
		}
		c = p
	}
	return 0, 0
}

// Leaves reports whether the statement that holds node id is followed, in its own block, by a return, a goto or a break
// that leaves the loop, so that it runs once per loop at most.
func Leaves(st *vx.File, id vx.NodeID) bool {
	for p := st.Parent(id); id > 1; id, p = p, st.Parent(p) {
		if k := st.Kind[p]; k == vx.KindBlockStmt || k == vx.KindCaseClause || k == vx.KindCommClause {
			break
		}
		if k := st.Kind[p]; k == vx.KindFuncLit || k == vx.KindFuncDecl || k == vx.KindForStmt || k == vx.KindRangeStmt {
			return false
		}
	}
	if st.Kind[id] == vx.KindReturnStmt {
		return true
	}
	p := st.Parent(id)
	var list []vx.NodeID
	inCase := false
	switch st.Kind[p] {
	case vx.KindBlockStmt:
		list = st.BlockStmt(p).List()
	case vx.KindCaseClause:
		list, inCase = st.CaseClause(p).Body(), true
	case vx.KindCommClause:
		list, inCase = st.CommClause(p).Body(), true
	default:
		return false
	}
	after := false
	for _, s := range list {
		if s == id {
			after = true
			continue
		}
		if !after {
			continue
		}
		switch st.Kind[s] {
		case vx.KindReturnStmt:
			return true
		case vx.KindBranchStmt:
			b := st.BranchStmt(s)
			switch st.TokKind[b.Tok()] {
			case scan.Goto:
				return true
			case scan.Break:
				if !inCase || b.Label() != 0 {
					return true
				}
			}
		}
	}
	return false
}

// List is a set of hot functions, each written "import/path" for every function of the package, "import/path.Func" or
// "import/path.Type.Method"; function literals inside a hot function are hot too.
type List struct{ entries map[string]bool }

// NewList parses the entries of a hot list, failing on an empty one.
func NewList(entries []string) (List, error) {
	l := List{entries: map[string]bool{}}
	for _, e := range entries {
		if e == "" {
			return List{}, errors.New("empty hot entry")
		}
		l.entries[e] = true
	}
	return l, nil
}

// Package reports whether a function of the package with import path pkg can be hot.
func (l List) Package(pkg string) bool {
	if pkg == "" {
		return false
	}
	for e := range l.entries {
		if e == pkg || len(e) > len(pkg) && e[len(pkg)] == '.' && strings.HasPrefix(e, pkg) {
			return true
		}
	}
	return false
}

// Name returns the hot function that encloses node id, as written after the package path, or "" when it is not hot.
func (l List) Name(t shallow.Tree, id vx.NodeID) string {
	if !l.Package(t.PkgPath) {
		return ""
	}
	st := t.Store
	fn := vx.NodeID(0)
	for c := id; c > 1; c = st.Parent(c) {
		if st.Kind[c] == vx.KindFuncDecl {
			fn = c
		}
	}
	if fn == 0 {
		return ""
	}
	name := funcName(t, fn)
	if l.entries[t.PkgPath] || l.entries[t.PkgPath+"."+name] {
		return name
	}
	return ""
}

func funcName(t shallow.Tree, fn vx.NodeID) string {
	st := t.Store
	d := st.FuncDecl(fn)
	name, _ := t.Ident(d.Name())
	if d.Recv() == 0 {
		return string(name)
	}
	fields := st.FieldList(d.Recv()).List()
	if len(fields) == 0 {
		return string(name)
	}
	typ := st.Field(fields[0]).Type()
	for {
		switch st.Kind[typ] {
		case vx.KindStarExpr:
			typ = st.StarExpr(typ).X()
			continue
		case vx.KindParenExpr:
			typ = st.ParenExpr(typ).X()
			continue
		case vx.KindIndexExpr:
			typ = st.IndexExpr(typ).X()
			continue
		case vx.KindIndexListExpr:
			typ = st.IndexListExpr(typ).X()
			continue
		case vx.KindIdent:
			recv, _ := t.Ident(typ)
			return string(recv) + "." + string(name)
		}
		return string(name)
	}
}

// Start returns the position of the first token of expression id, as go/ast's Pos.
func Start(t shallow.Tree, id vx.NodeID) token.Pos {
	st := t.Store
	for {
		switch st.Kind[id] {
		case vx.KindIdent:
			_, pos := t.Ident(id)
			return pos
		case vx.KindSelectorExpr:
			id = st.SelectorExpr(id).X()
		case vx.KindCallExpr:
			id = st.CallExpr(id).Fun()
		case vx.KindIndexExpr:
			id = st.IndexExpr(id).X()
		case vx.KindSliceExpr:
			id = st.SliceExpr(id).X()
		case vx.KindTypeAssertExpr:
			id = st.TypeAssertExpr(id).X()
		case vx.KindBinaryExpr:
			id = st.BinaryExpr(id).X()
		case vx.KindCompositeLit:
			if typ := st.CompositeLit(id).Type(); typ != 0 {
				id = typ
				continue
			}
			return t.Tok(st.Tok[id])
		default:
			return t.Tok(st.Tok[id])
		}
	}
}

// Same reports whether two expressions name the same variable: identifiers, selectors, dereferences and parentheses
// with the same spelling.
func Same(t shallow.Tree, a, b vx.NodeID) bool {
	st := t.Store
	for {
		if a == 0 || b == 0 {
			return false
		}
		ka, kb := st.Kind[a], st.Kind[b]
		if ka == vx.KindParenExpr {
			a = st.ParenExpr(a).X()
			continue
		}
		if kb == vx.KindParenExpr {
			b = st.ParenExpr(b).X()
			continue
		}
		if ka != kb {
			return false
		}
		switch ka {
		case vx.KindIdent:
			x, _ := t.Ident(a)
			y, _ := t.Ident(b)
			return string(x) == string(y)
		case vx.KindSelectorExpr:
			x, _ := t.Ident(st.SelectorExpr(a).Sel())
			y, _ := t.Ident(st.SelectorExpr(b).Sel())
			if string(x) != string(y) {
				return false
			}
			a, b = st.SelectorExpr(a).X(), st.SelectorExpr(b).X()
		case vx.KindStarExpr:
			a, b = st.StarExpr(a).X(), st.StarExpr(b).X()
		default:
			return false
		}
	}
}
