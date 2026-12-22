package format

import (
	"bytes"
	"go/ast"

	"github.com/versatile-sh/vxc/fmt/internal/gofmt"
	vx "github.com/versatile-sh/vxc/parser/ast"
	"github.com/versatile-sh/vxc/parser/syntax"
)

// RulesIdle reports whether no rewrite rule can match src, proved on the node store, so gofmt's rewrite stage changes
// nothing; false means unknown.
func (c *Checker) RulesIdle(src []byte, rules []gofmt.Rule) bool {
	var live []ast.Expr
	for _, r := range rules {
		if r.Err() != nil {
			return false
		}
		if mayContain(src, r.Pattern()) {
			live = append(live, r.Pattern())
		}
	}
	if len(live) == 0 {
		return true
	}
	if c == nil {
		c = new(Checker)
	}
	defer c.release(src)
	c.parser.Bodies = syntax.All
	f, err := c.parser.Parse(src)
	if err != nil || f == nil {
		return false
	}
	for _, p := range live {
		if mayMatchFile(f, p) {
			return false
		}
	}
	return true
}

func mayContain(src []byte, pattern ast.Expr) bool {
	found := true
	ast.Inspect(pattern, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.InterfaceType:
			found = found && bytes.Contains(src, []byte("interface"))
		case *ast.Ident:
			found = found && (gofmt.IsWildcard(n.Name) || bytes.Contains(src, []byte(n.Name)))
		}
		return found
	})
	return found
}

func mayMatchFile(f *vx.File, pattern ast.Expr) bool {
	var kind vx.Kind
	switch pattern.(type) {
	case *ast.InterfaceType:
		kind = vx.KindInterfaceType
	case *ast.SliceExpr:
		kind = vx.KindSliceExpr
	case *ast.CallExpr:
		kind = vx.KindCallExpr
	default:
		return true
	}
	hit := false
	f.Each(kind, func(id vx.NodeID) { hit = hit || mayMatch(f, pattern, id) })
	return hit
}

func mayMatch(f *vx.File, pattern ast.Expr, id vx.NodeID) bool {
	if pattern == nil || id == 0 {
		return pattern == nil && id == 0
	}
	switch p := pattern.(type) {
	case *ast.Ident:
		return gofmt.IsWildcard(p.Name) || f.Kind[id] == vx.KindIdent && string(f.Name(f.Ident(id).NameID())) == p.Name
	case *ast.InterfaceType:
		if f.Kind[id] != vx.KindInterfaceType {
			return false
		}
		m := f.InterfaceType(id).Methods()
		return m == 0 || (len(p.Methods.List) == 0) == (len(f.FieldList(m).List()) == 0)
	case *ast.SliceExpr:
		if f.Kind[id] != vx.KindSliceExpr {
			return false
		}
		s := f.SliceExpr(id)
		return mayMatch(f, p.X, s.X()) && mayMatch(f, p.Low, s.Low()) && mayMatch(f, p.High, s.High()) && mayMatch(f, p.Max, s.Max())
	case *ast.CallExpr:
		if f.Kind[id] != vx.KindCallExpr {
			return false
		}
		call := f.CallExpr(id)
		args := call.Args()
		if len(args) != len(p.Args) || !mayMatch(f, p.Fun, call.Fun()) {
			return false
		}
		for i, a := range p.Args {
			if !mayMatch(f, a, args[i]) {
				return false
			}
		}
	}
	return true
}
