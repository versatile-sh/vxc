package gocognit

import (
	"go/ast"
)

func recursiveFuncs(files []*ast.File) map[*ast.FuncDecl]bool {
	var decls []*ast.FuncDecl
	byName := make(map[string]*ast.FuncDecl)
	for _, f := range files {
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			decls = append(decls, fn)
			if fn.Recv == nil {
				byName[fn.Name.Name] = fn
			}
		}
	}
	adjacency := make(map[*ast.FuncDecl][]*ast.FuncDecl, len(decls))
	for _, fn := range decls {
		adjacency[fn] = callees(fn, byName)
	}
	return recursiveNodes(decls, adjacency)
}

func callees(fn *ast.FuncDecl, byName map[string]*ast.FuncDecl) []*ast.FuncDecl {
	var out []*ast.FuncDecl
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if target := resolveCall(call.Fun, fn, byName); target != nil {
				out = append(out, target)
			}
		}
		return true
	})
	return out
}

func resolveCall(fun ast.Expr, current *ast.FuncDecl, byName map[string]*ast.FuncDecl) *ast.FuncDecl {
	switch f := fun.(type) {
	case *ast.ParenExpr:
		return resolveCall(f.X, current, byName)
	case *ast.IndexExpr:
		return resolveCall(f.X, current, byName)
	case *ast.IndexListExpr:
		return resolveCall(f.X, current, byName)
	case *ast.Ident:
		if f.Obj != nil {
			if fd, ok := f.Obj.Decl.(*ast.FuncDecl); ok && fd.Body != nil {
				return fd
			}
			return nil
		}
		return byName[f.Name]
	case *ast.SelectorExpr:
		if current.Recv != nil && f.Sel.Name == current.Name.Name {
			if id, ok := f.X.(*ast.Ident); ok && isReceiverName(current, id.Name) {
				return current
			}
		}
	}
	return nil
}

func isReceiverName(fn *ast.FuncDecl, name string) bool {
	for _, field := range fn.Recv.List {
		for _, id := range field.Names {
			if id.Name == name {
				return true
			}
		}
	}
	return false
}

func recursiveNodes(nodes []*ast.FuncDecl, adjacency map[*ast.FuncDecl][]*ast.FuncDecl) map[*ast.FuncDecl]bool {
	recursive := make(map[*ast.FuncDecl]bool)
	index := make(map[*ast.FuncDecl]int)
	low := make(map[*ast.FuncDecl]int)
	onStack := make(map[*ast.FuncDecl]bool)
	var stack []*ast.FuncDecl

	var connect func(v *ast.FuncDecl)
	connect = func(v *ast.FuncDecl) {
		index[v] = len(index)
		low[v] = index[v]
		stack = append(stack, v)
		onStack[v] = true
		for _, w := range adjacency[v] {
			if _, seen := index[w]; !seen {
				connect(w)
				low[v] = min(low[v], low[w])
			} else if onStack[w] {
				low[v] = min(low[v], index[w])
			}
		}
		if low[v] != index[v] {
			return
		}
		var component []*ast.FuncDecl
		for {
			w := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			onStack[w] = false
			component = append(component, w)
			if w == v {
				break
			}
		}
		if len(component) > 1 {
			for _, w := range component {
				recursive[w] = true
			}
		}
	}
	for _, v := range nodes {
		if _, seen := index[v]; !seen {
			connect(v)
		}
	}
	for _, v := range nodes {
		for _, w := range adjacency[v] {
			if w == v {
				recursive[v] = true
				break
			}
		}
	}
	return recursive
}
