package check

import (
	"fmt"
	"go/ast"
	"go/token"
	"reflect"
)

var ignored = map[reflect.Type]bool{
	reflect.TypeFor[token.Pos]():         true,
	resolved():                           true,
	reflect.TypeFor[*ast.CommentGroup](): true,
}

func resolved() reflect.Type {
	obj, _ := reflect.TypeFor[ast.Ident]().FieldByName("Obj")
	return obj.Type
}

// Same reports whether upstream's pattern matcher takes two pieces of syntax for the same when a pattern names both
// with one binding: equal trees, whatever their positions, comments, parentheses and labels.
func Same(l, r any) bool {
	switch x := l.(type) {
	case *ast.ParenExpr:
		return Same(x.X, r)
	case *ast.ExprStmt:
		return Same(x.X, r)
	case *ast.DeclStmt:
		return Same(x.Decl, r)
	case *ast.LabeledStmt:
		return Same(x.Stmt, r)
	case *ast.BlockStmt:
		if x == nil {
			return Same(nil, r)
		}
		return Same(x.List, r)
	case *ast.FieldList:
		if x == nil {
			return Same(nil, r)
		}
		return Same(x.List, r)
	}
	switch x := r.(type) {
	case *ast.ParenExpr:
		return Same(l, x.X)
	case *ast.ExprStmt:
		return Same(l, x.X)
	case *ast.DeclStmt:
		return Same(l, x.Decl)
	case *ast.LabeledStmt:
		return Same(l, x.Stmt)
	case *ast.BlockStmt:
		if x == nil {
			return Same(l, nil)
		}
		return Same(l, x.List)
	case *ast.FieldList:
		if x == nil {
			return Same(l, nil)
		}
		return Same(l, x.List)
	case *ast.BasicLit:
		if x == nil {
			return Same(l, nil)
		}
	}
	if l == nil || r == nil {
		return l == r
	}
	ln, lok := l.(ast.Node)
	rn, rok := r.(ast.Node)
	if lok && rok {
		return sameNodes(ln, rn)
	}
	return sameLists[ast.Expr](l, r) || sameLists[ast.Stmt](l, r) || sameLists[*ast.Field](l, r)
}

func sameLists[N ast.Node](l, r any) bool {
	ls, lok := l.([]N)
	rs, rok := r.([]N)
	if !lok && !rok {
		return false
	}
	if !rok {
		one, ok := r.(N)
		if !ok {
			return false
		}
		rs = []N{one}
	}
	if !lok {
		one, ok := l.(N)
		if !ok {
			return false
		}
		ls = []N{one}
	}
	if len(ls) != len(rs) {
		return false
	}
	for i := range ls {
		if !Same(ls[i], rs[i]) {
			return false
		}
	}
	return true
}

func sameNodes(l, r ast.Node) bool {
	a, b := reflect.ValueOf(l), reflect.ValueOf(r)
	if a.Type() != b.Type() {
		return false
	}
	if a.IsNil() || b.IsNil() {
		return a.IsNil() == b.IsNil()
	}
	a, b = a.Elem(), b.Elem()
	for i := range a.NumField() {
		af, bf := a.Field(i), b.Field(i)
		if ignored[af.Type()] {
			continue
		}
		switch af.Kind() {
		case reflect.Slice:
			if af.Len() != bf.Len() {
				return false
			}
			for j := range af.Len() {
				if !Same(af.Index(j).Interface().(ast.Node), bf.Index(j).Interface().(ast.Node)) {
					return false
				}
			}
		case reflect.String:
			if af.String() != bf.String() {
				return false
			}
		case reflect.Int:
			if af.Int() != bf.Int() {
				return false
			}
		case reflect.Bool:
			if af.Bool() != bf.Bool() {
				return false
			}
		case reflect.Pointer, reflect.Interface:
			if !Same(af.Interface(), bf.Interface()) {
				return false
			}
		default:
			panic(fmt.Sprintf("syntax field of kind %s", af.Kind()))
		}
	}
	return true
}
