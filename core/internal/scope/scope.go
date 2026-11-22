// Package scope finds the uses of named package-level functions of one imported package in a file, honouring import
// aliases, dot imports and local declarations that shadow the import.
package scope

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/versatile-sh/go-versatile/port"
)

// Uses calls report for every selector or dot-imported identifier that names one of names in the package at importPath.
// A local declaration shadows the import only inside its own scope, and declaring identifiers are never uses.
func Uses(f *ast.File, importPath string, names map[string]bool, report func(pos token.Pos, name string)) {
	qualifiers, dot := imports(f, importPath)
	if len(qualifiers) == 0 && !dot {
		return
	}
	declared := declaredScopes(f)
	skip := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			skip[n.Sel] = true
			if x, ok := n.X.(*ast.Ident); ok && qualifiers[x.Name] && !declared.shadowed(x.Name, x.Pos()) && names[n.Sel.Name] {
				report(n.Sel.Pos(), n.Sel.Name)
			}
		case *ast.Field:
			for _, id := range n.Names {
				skip[id] = true
			}
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok {
				skip[id] = true
			}
		case *ast.FuncDecl:
			skip[n.Name] = true
		case *ast.TypeSpec:
			skip[n.Name] = true
		case *ast.ValueSpec:
			for _, id := range n.Names {
				skip[id] = true
			}
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				skipIdents(skip, n.Lhs...)
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				skipIdents(skip, n.Key, n.Value)
			}
		case *ast.Ident:
			if dot && names[n.Name] && !skip[n] && !declared.shadowed(n.Name, n.Pos()) {
				report(n.Pos(), n.Name)
			}
		}
		return true
	})
}

// Wants returns the uses of names that the imports of importPath allow in f, one per qualifier plus one bare for a dot import.
func Wants(f *ast.File, importPath string, names map[string]bool) []port.Use {
	qualifiers, dot := imports(f, importPath)
	match := func(name []byte) bool { return names[string(name)] }
	var out []port.Use
	for q := range qualifiers {
		out = append(out, port.Use{Qualifier: q, Match: match})
	}
	if dot {
		out = append(out, port.Use{Match: match})
	}
	return out
}

func skipIdents(skip map[*ast.Ident]bool, exprs ...ast.Expr) {
	for _, e := range exprs {
		if id, ok := e.(*ast.Ident); ok {
			skip[id] = true
		}
	}
}

func imports(f *ast.File, importPath string) (map[string]bool, bool) {
	qualifiers := map[string]bool{}
	dot := false
	for _, spec := range f.Imports {
		if p, err := strconv.Unquote(spec.Path.Value); err != nil || p != importPath {
			continue
		}
		switch {
		case spec.Name == nil:
			qualifiers[defaultName(importPath)] = true
		case spec.Name.Name == ".":
			dot = true
		case spec.Name.Name != "_":
			qualifiers[spec.Name.Name] = true
		}
	}
	return qualifiers, dot
}

func defaultName(importPath string) string {
	for i := len(importPath) - 1; i >= 0; i-- {
		if importPath[i] == '/' {
			return importPath[i+1:]
		}
	}
	return importPath
}

type scope struct {
	name     string
	from, to token.Pos
}

type scopes []scope

func (ss scopes) shadowed(name string, pos token.Pos) bool {
	for _, s := range ss {
		if s.name == name && s.from <= pos && pos < s.to {
			return true
		}
	}
	return false
}

func declaredScopes(f *ast.File) scopes {
	var out scopes
	add := func(from, to token.Pos, ids ...*ast.Ident) {
		for _, id := range ids {
			out = append(out, scope{id.Name, from, to})
		}
	}
	fields := func(l *ast.FieldList, from, to token.Pos) {
		if l == nil {
			return
		}
		for _, fld := range l.List {
			add(from, to, fld.Names...)
		}
	}
	function := func(n ast.Node, t *ast.FuncType, recv *ast.FieldList) {
		fields(recv, n.Pos(), n.End())
		fields(t.TypeParams, n.Pos(), n.End())
		fields(t.Params, n.Pos(), n.End())
		fields(t.Results, n.Pos(), n.End())
	}
	var stack []ast.Node
	enclosingEnd := func() token.Pos {
		for i := len(stack) - 2; i >= 0; i-- {
			switch stack[i].(type) {
			case *ast.BlockStmt, *ast.CaseClause, *ast.CommClause, *ast.IfStmt, *ast.ForStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.File:
				return stack[i].End()
			}
		}
		return f.End()
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.FuncDecl:
			function(n, n.Type, n.Recv)
		case *ast.FuncLit:
			function(n, n.Type, nil)
		case *ast.ValueSpec:
			add(n.End(), enclosingEnd(), n.Names...)
		case *ast.TypeSpec:
			add(n.Name.Pos(), enclosingEnd(), n.Name)
		case *ast.AssignStmt:
			if n.Tok == token.DEFINE {
				for _, l := range n.Lhs {
					if id, ok := l.(*ast.Ident); ok {
						add(n.End(), enclosingEnd(), id)
					}
				}
			}
		case *ast.RangeStmt:
			if n.Tok == token.DEFINE {
				for _, e := range []ast.Expr{n.Key, n.Value} {
					if id, ok := e.(*ast.Ident); ok {
						add(n.Body.Pos(), n.End(), id)
					}
				}
			}
		}
		return true
	})
	return out
}
