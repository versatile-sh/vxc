// Package clockseam is the clockseam rule of go-lint (MIT, see NOTICE) as a per-file syntax rule: no wall-clock reads
// outside the composition root, tests, test kits and clock packages.
package clockseam

import (
	"go/ast"
	"go/token"
	"path"
	"strconv"
	"strings"

	"github.com/versatile-sh/go-versatile/core/internal/module"
	"github.com/versatile-sh/go-versatile/port"
)

// Name is the rule name used in findings and in rule selection.
const Name = "clock-seam"

const message = "read time through the injected clock port"

var funcs = map[string]bool{"Now": true, "Since": true, "Until": true}

// Rule reports time.Now, time.Since and time.Until, as calls or function values, outside app/, cmd/, main packages, tests and clock packages.
// A clock package's folder or name starts or ends with "clock".
type Rule struct{}

// Name returns the rule name.
func (Rule) Name() string { return Name }

// Check runs the rule on one file; the time import is resolved by name, and a local that shadows it silences only the scope it is declared in.
func (Rule) Check(f port.File, report port.Report) {
	if f.Test || ast.IsGenerated(f.AST) {
		return
	}
	if rel, ok := module.Rel(f); ok && (module.CompositionRoot(f, rel) || module.TestKit(rel) || clockName(path.Base(rel)) || clockName(f.AST.Name.Name)) {
		return
	}
	qualifiers, dot := timeImports(f.AST)
	if len(qualifiers) == 0 && !dot {
		return
	}
	declared := declaredScopes(f.AST)
	skip := map[*ast.Ident]bool{}
	ast.Inspect(f.AST, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectorExpr:
			skip[n.Sel] = true
			if x, ok := n.X.(*ast.Ident); ok && qualifiers[x.Name] && !declared.shadowed(x.Name, x.Pos()) && funcs[n.Sel.Name] {
				report(n.Sel.Pos(), "time.%s: %s", n.Sel.Name, message)
			}
		case *ast.Field:
			for _, id := range n.Names {
				skip[id] = true
			}
		case *ast.KeyValueExpr:
			if id, ok := n.Key.(*ast.Ident); ok {
				skip[id] = true
			}
		case *ast.Ident:
			if dot && funcs[n.Name] && !skip[n] && !declared.shadowed(n.Name, n.Pos()) {
				report(n.Pos(), "time.%s: %s", n.Name, message)
			}
		}
		return true
	})
}

func clockName(name string) bool {
	return strings.HasPrefix(name, "clock") || strings.HasSuffix(name, "clock")
}

func timeImports(f *ast.File) (map[string]bool, bool) {
	qualifiers := map[string]bool{}
	dot := false
	for _, spec := range f.Imports {
		if p, err := strconv.Unquote(spec.Path.Value); err != nil || p != "time" {
			continue
		}
		switch {
		case spec.Name == nil:
			qualifiers["time"] = true
		case spec.Name.Name == ".":
			dot = true
		case spec.Name.Name != "_":
			qualifiers[spec.Name.Name] = true
		}
	}
	return qualifiers, dot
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
			if len(stack) > 2 {
				break
			}
			add(f.Pos(), f.End(), n.Names...)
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
