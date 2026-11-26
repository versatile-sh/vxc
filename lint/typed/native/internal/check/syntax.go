package check

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Inner returns the statement upstream's matcher compares with a statement pattern: s itself, or what a label and
// blocks of exactly one statement wrap.
func Inner(s ast.Stmt) ast.Stmt {
	for {
		switch x := s.(type) {
		case *ast.LabeledStmt:
			s = x.Stmt
		case *ast.BlockStmt:
			if len(x.List) != 1 {
				return s
			}
			s = x.List[0]
		default:
			return s
		}
	}
}

// Absent reports whether upstream's matcher takes a statement for nil: no statement, or an empty block.
func Absent(s ast.Stmt) bool {
	block, ok := s.(*ast.BlockStmt)
	return s == nil || ok && block.List == nil
}

// One returns the only expression of a list once its parentheses are removed, as a pattern that is no list matches it.
func One(list []ast.Expr) (ast.Expr, bool) {
	if len(list) != 1 {
		return nil, false
	}
	return ast.Unparen(list[0]), true
}

// Builtin reports whether e, once its parentheses are removed, is the identifier of the named predeclared object.
func Builtin(info *types.Info, e ast.Expr, name string) bool {
	id, ok := ast.Unparen(e).(*ast.Ident)
	return ok && id.Name == name && info.ObjectOf(id) == types.Universe.Lookup(name)
}

// Recalls reports whether e names obj the way upstream's matcher compares an object bound earlier with a later
// expression: an identifier or a selector whose selected identifier resolves to obj, parentheses removed.
func Recalls(info *types.Info, obj types.Object, e ast.Expr) bool {
	if obj == nil {
		return false
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return obj == info.ObjectOf(x)
	case *ast.SelectorExpr:
		return obj == info.ObjectOf(x.Sel)
	}
	return false
}

// Symbol returns the name and object upstream's Symbol pattern finds in e: a function, builtin, or package-level type,
// constant or variable; a type alias whose own name is not wanted is followed to the type it names.
func Symbol(info *types.Info, e ast.Expr, wanted func(string) bool) (string, types.Object) {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.IndexExpr:
		e = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		e = ast.Unparen(x.X)
	}
	var obj types.Object
	switch x := e.(type) {
	case *ast.Ident:
		obj = info.ObjectOf(x)
	case *ast.SelectorExpr:
		obj = info.ObjectOf(x.Sel)
	default:
		return "", nil
	}
	switch o := obj.(type) {
	case *types.Func:
		return o.FullName(), o
	case *types.Builtin:
		return o.Name(), o
	case *types.TypeName:
		for t := o; ; {
			if t.Parent() != t.Pkg().Scope() {
				return "", nil
			}
			name := types.TypeString(t.Type(), nil)
			if wanted(name) || !t.IsAlias() {
				return name, o
			}
			switch u := types.Unalias(t.Type()).(type) {
			case interface{ Obj() *types.TypeName }:
				t = u.Obj()
			case *types.Basic:
				return u.Name(), o
			default:
				return "", nil
			}
		}
	case *types.Const, *types.Var:
		if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() {
			return "", nil
		}
		return fmt.Sprintf("%s.%s", o.Pkg().Path(), o.Name()), o
	}
	return "", nil
}

// MayHaveSideEffects reports whether evaluating e may have side effects, as upstream decides it without purity facts:
// every call may.
func MayHaveSideEffects(e ast.Expr) bool {
	switch x := e.(type) {
	case *ast.BadExpr, *ast.CallExpr:
		return true
	case *ast.Ellipsis:
		return MayHaveSideEffects(x.Elt)
	case *ast.FuncLit, *ast.ArrayType, *ast.StructType, *ast.FuncType, *ast.InterfaceType, *ast.MapType, *ast.ChanType,
		*ast.BasicLit, *ast.Ident:
		return false
	case *ast.BinaryExpr:
		return MayHaveSideEffects(x.X) || MayHaveSideEffects(x.Y)
	case *ast.CompositeLit:
		if MayHaveSideEffects(x.Type) {
			return true
		}
		for _, elt := range x.Elts {
			if MayHaveSideEffects(elt) {
				return true
			}
		}
		return false
	case *ast.IndexExpr:
		return MayHaveSideEffects(x.X) || MayHaveSideEffects(x.Index)
	case *ast.IndexListExpr:
		if MayHaveSideEffects(x.X) {
			return true
		}
		for _, idx := range x.Indices {
			if MayHaveSideEffects(idx) {
				return true
			}
		}
		return false
	case *ast.KeyValueExpr:
		return MayHaveSideEffects(x.Key) || MayHaveSideEffects(x.Value)
	case *ast.SelectorExpr:
		return MayHaveSideEffects(x.X)
	case *ast.SliceExpr:
		return MayHaveSideEffects(x.X) || MayHaveSideEffects(x.Low) || MayHaveSideEffects(x.High) || MayHaveSideEffects(x.Max)
	case *ast.StarExpr:
		return MayHaveSideEffects(x.X)
	case *ast.TypeAssertExpr:
		return MayHaveSideEffects(x.X)
	case *ast.UnaryExpr:
		return MayHaveSideEffects(x.X) || x.Op == token.ARROW || x.Op == token.AND
	case *ast.ParenExpr:
		return MayHaveSideEffects(x.X)
	case nil:
		return false
	}
	panic(fmt.Sprintf("internal error: unhandled type %T", e))
}

// ShortRange is the range upstream reports for an if statement when it asks for a short one: up to the condition's end.
func ShortRange(s *ast.IfStmt) (token.Pos, token.Pos) { return s.Pos(), s.Cond.End() }

// DocText returns the text of a doc comment without its surrounding white space, as the stylecheck checks read it, and
// whether any is left.
func DocText(doc *ast.CommentGroup) (string, bool) {
	if doc == nil {
		return "", false
	}
	text := strings.TrimSpace(doc.Text())
	return text, text != ""
}
