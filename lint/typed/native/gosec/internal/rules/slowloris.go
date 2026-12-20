package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/core"
	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/issue"
)

type slowloris struct {
	issue.MetaData
}

type slowlorisFileState struct {
	boundLits      map[*ast.CompositeLit]types.Object
	timeoutAssigns map[types.Object][]token.Pos
}

func isReadTimeoutField(name string) bool {
	return name == "ReadHeaderTimeout" || name == "ReadTimeout"
}

func disablesTimeout(expr ast.Expr, ctx *core.Context) bool {
	tv, ok := ctx.Info.Types[expr]
	return ok && tv.Value != nil && tv.Value.Kind() == constant.Int && constant.Sign(tv.Value) <= 0
}

func isHTTPServerType(t types.Type) bool {
	if t == nil {
		return false
	}
	if ptr, ok := t.Underlying().(*types.Pointer); ok {
		t = ptr.Elem()
	}
	return t.String() == "net/http.Server"
}

func containsReadHeaderTimeout(node *ast.CompositeLit, ctx *core.Context) bool {
	if node == nil {
		return false
	}
	for _, elt := range node.Elts {
		if kv, ok := elt.(*ast.KeyValueExpr); ok {
			if ident, ok := kv.Key.(*ast.Ident); ok {
				if isReadTimeoutField(ident.Name) && !disablesTimeout(kv.Value, ctx) {
					return true
				}
			}
		}
	}
	return false
}

func serverLiteral(expr ast.Expr) *ast.CompositeLit {
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && unary.Op == token.AND {
		expr = ast.Unparen(unary.X)
	}
	lit, _ := expr.(*ast.CompositeLit)
	return lit
}

func serverObject(expr ast.Expr, ctx *core.Context) types.Object {
	switch e := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return ctx.Info.ObjectOf(e)
	case *ast.SelectorExpr:
		return ctx.Info.ObjectOf(e.Sel)
	}
	return nil
}

func newSlowlorisFileState(ctx *core.Context) *slowlorisFileState {
	state := &slowlorisFileState{
		boundLits:      make(map[*ast.CompositeLit]types.Object),
		timeoutAssigns: make(map[types.Object][]token.Pos),
	}
	if ctx.Root == nil {
		return state
	}

	bind := func(lhs, rhs ast.Expr) {
		lit := serverLiteral(rhs)
		if lit == nil {
			return
		}
		if obj := serverObject(lhs, ctx); obj != nil {
			state.boundLits[lit] = obj
		}
	}

	ast.Inspect(ctx.Root, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.AssignStmt:
			if len(node.Lhs) == len(node.Rhs) {
				for i, lhs := range node.Lhs {
					bind(lhs, node.Rhs[i])
				}
			}
			for i, lhs := range node.Lhs {
				sel, ok := ast.Unparen(lhs).(*ast.SelectorExpr)
				if !ok || !isReadTimeoutField(sel.Sel.Name) {
					continue
				}
				if len(node.Lhs) == len(node.Rhs) && disablesTimeout(node.Rhs[i], ctx) {
					continue
				}
				obj := serverObject(sel.X, ctx)
				if obj == nil || !isHTTPServerType(obj.Type()) {
					continue
				}
				state.timeoutAssigns[obj] = append(state.timeoutAssigns[obj], node.Pos())
			}
		case *ast.ValueSpec:
			if len(node.Names) == len(node.Values) {
				for i, name := range node.Names {
					bind(name, node.Values[i])
				}
			}
		}
		return true
	})
	return state
}

func (r *slowloris) timeoutAssignedLater(node *ast.CompositeLit, ctx *core.Context) bool {
	state, ok := ctx.PassedValues[r.ID()].(*slowlorisFileState)
	if !ok {
		state = newSlowlorisFileState(ctx)
		ctx.PassedValues[r.ID()] = state
	}
	obj, ok := state.boundLits[node]
	if !ok {
		return false
	}
	for _, pos := range state.timeoutAssigns[obj] {
		if pos > node.End() {
			return true
		}
	}
	return false
}

func (r *slowloris) Match(n ast.Node, ctx *core.Context) (*issue.Issue, error) {
	switch node := n.(type) {
	case *ast.CompositeLit:
		actualType := ctx.Info.TypeOf(node.Type)
		if actualType != nil && actualType.String() == "net/http.Server" {
			if !containsReadHeaderTimeout(node, ctx) && !r.timeoutAssignedLater(node, ctx) {
				return ctx.NewIssue(node, r.ID(), r.What, r.Severity, r.Confidence), nil
			}
		}
	}
	return nil, core.ErrNoIssue
}

func newSlowloris(id string, _ core.Config) (core.Rule, []ast.Node) {
	return &slowloris{
		MetaData: issue.NewMetaData(id, "Potential Slowloris Attack because ReadHeaderTimeout is not configured in the http.Server", issue.Medium, issue.Low),
	}, []ast.Node{(*ast.CompositeLit)(nil)}
}
