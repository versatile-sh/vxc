package gocognit

import (
	"go/ast"
	"go/token"
)

func complexity(fn *ast.FuncDecl, recursive bool) int {
	v := &visitor{}
	ast.Walk(v, fn)
	if recursive {
		v.complexity++
	}
	return v.complexity
}

type visitor struct {
	complexity      int
	nesting         int
	elseNodes       map[ast.Node]bool
	calculatedExprs map[ast.Expr]bool
}

func (v *visitor) nestInc() {
	v.complexity += v.nesting + 1
}

func (v *visitor) Visit(n ast.Node) ast.Visitor {
	switch n := n.(type) {
	case *ast.IfStmt:
		return v.visitIf(n)
	case *ast.SwitchStmt:
		return v.visitSwitch(n)
	case *ast.TypeSwitchStmt:
		return v.visitTypeSwitch(n)
	case *ast.SelectStmt:
		return v.visitSelect(n)
	case *ast.ForStmt:
		return v.visitFor(n)
	case *ast.RangeStmt:
		return v.visitRange(n)
	case *ast.FuncLit:
		return v.visitFuncLit(n)
	case *ast.BranchStmt:
		if n.Label != nil {
			v.complexity++
		}
	case *ast.BinaryExpr:
		v.visitBinary(n)
	}
	return v
}

func (v *visitor) visitIf(n *ast.IfStmt) ast.Visitor {
	if v.elseNodes[n] {
		v.complexity++
	} else {
		v.nestInc()
	}
	if n.Init != nil {
		ast.Walk(v, n.Init)
	}
	ast.Walk(v, n.Cond)
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	switch e := n.Else.(type) {
	case *ast.BlockStmt:
		v.complexity++
		v.nesting++
		ast.Walk(v, e)
		v.nesting--
	case *ast.IfStmt:
		if v.elseNodes == nil {
			v.elseNodes = make(map[ast.Node]bool)
		}
		v.elseNodes[e] = true
		ast.Walk(v, e)
	}
	return nil
}

func (v *visitor) visitSwitch(n *ast.SwitchStmt) ast.Visitor {
	v.nestInc()
	if n.Init != nil {
		ast.Walk(v, n.Init)
	}
	if n.Tag != nil {
		ast.Walk(v, n.Tag)
	}
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitTypeSwitch(n *ast.TypeSwitchStmt) ast.Visitor {
	v.nestInc()
	if n.Init != nil {
		ast.Walk(v, n.Init)
	}
	if n.Assign != nil {
		ast.Walk(v, n.Assign)
	}
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitSelect(n *ast.SelectStmt) ast.Visitor {
	v.nestInc()
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitFor(n *ast.ForStmt) ast.Visitor {
	v.nestInc()
	if n.Init != nil {
		ast.Walk(v, n.Init)
	}
	if n.Cond != nil {
		ast.Walk(v, n.Cond)
	}
	if n.Post != nil {
		ast.Walk(v, n.Post)
	}
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitRange(n *ast.RangeStmt) ast.Visitor {
	v.nestInc()
	if n.Key != nil {
		ast.Walk(v, n.Key)
	}
	if n.Value != nil {
		ast.Walk(v, n.Value)
	}
	ast.Walk(v, n.X)
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitFuncLit(n *ast.FuncLit) ast.Visitor {
	ast.Walk(v, n.Type)
	v.nesting++
	ast.Walk(v, n.Body)
	v.nesting--
	return nil
}

func (v *visitor) visitBinary(n *ast.BinaryExpr) {
	if !isLogical(n.Op) || v.calculatedExprs[n] {
		return
	}
	var last token.Token
	for _, op := range v.collectOps(n) {
		if last != op {
			v.complexity++
			last = op
		}
	}
}

func (v *visitor) collectOps(exp ast.Expr) []token.Token {
	if v.calculatedExprs == nil {
		v.calculatedExprs = make(map[ast.Expr]bool)
	}
	v.calculatedExprs[exp] = true
	switch e := exp.(type) {
	case *ast.ParenExpr:
		return v.collectOps(e.X)
	case *ast.BinaryExpr:
		x := v.collectOps(e.X)
		var out []token.Token
		out = append(out, x...)
		if isLogical(e.Op) {
			out = append(out, e.Op)
		}
		return append(out, v.collectOps(e.Y)...)
	}
	return nil
}

func isLogical(op token.Token) bool {
	return op == token.LAND || op == token.LOR
}
