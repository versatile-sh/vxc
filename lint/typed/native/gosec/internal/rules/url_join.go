package rules

import (
	"go/ast"
	"go/token"

	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/core"
	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/issue"
)

type urlJoin struct {
	callListRule
	methodCalls  core.CallList
	escapedCalls core.CallList
}

func (r *urlJoin) Match(n ast.Node, c *core.Context) (*issue.Issue, error) {
	call, ok := n.(*ast.CallExpr)
	if !ok {
		return nil, core.ErrNoIssue
	}
	var elems []ast.Expr
	switch {
	case r.calls.ContainsPkgCallExpr(n, c, false) != nil:
		elems = call.Args[1:]
	case r.methodCalls.ContainsCallExpr(n, c) != nil:
		elems = call.Args
	}
	for _, elem := range elems {
		if !r.isEscaped(elem, c) {
			return c.NewIssue(n, r.ID(), r.What, r.Severity, r.Confidence), nil
		}
	}
	return nil, core.ErrNoIssue
}

func (r *urlJoin) isEscaped(e ast.Expr, c *core.Context) bool {
	switch node := e.(type) {
	case *ast.BasicLit:
		return node.Kind == token.STRING
	case *ast.ParenExpr:
		return r.isEscaped(node.X, c)
	case *ast.CallExpr:
		if r.escapedCalls.ContainsPkgCallExpr(node, c, false) != nil {
			return true
		}
	case *ast.BinaryExpr:
		return node.Op == token.ADD &&
			r.isEscaped(node.X, c) &&
			r.isEscaped(node.Y, c)
	}
	if c.Info != nil {
		if tv, ok := c.Info.Types[e]; ok && tv.Value != nil {
			return true
		}
	}
	return false
}

func newURLJoinPath(id string, _ core.Config) (core.Rule, []ast.Node) {
	rule := &urlJoin{
		callListRule: newCallListRule(id, "Potential path traversal via unescaped url.JoinPath element", issue.Medium, issue.Medium),
		methodCalls:  core.NewCallList(),
		escapedCalls: core.NewCallList(),
	}
	rule.AddAll("net/url", "JoinPath")
	rule.methodCalls.Add("*net/url.URL", "JoinPath")
	rule.methodCalls.Add("net/url.URL", "JoinPath")
	rule.escapedCalls.AddAll("net/url", "PathEscape")
	return rule, []ast.Node{(*ast.CallExpr)(nil)}
}
