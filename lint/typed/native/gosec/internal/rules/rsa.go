package rules

import (
	"fmt"
	"go/ast"
	"go/constant"

	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/core"
	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/issue"
)

type weakKeyStrength struct {
	callListRule
	bits int
}

func (w *weakKeyStrength) Match(n ast.Node, c *core.Context) (*issue.Issue, error) {
	if callExpr := w.calls.ContainsPkgCallExpr(n, c, false); callExpr != nil {
		if bits, ok := rsaKeyBits(callExpr.Args[1], c); ok && bits < int64(w.bits) {
			return c.NewIssue(n, w.ID(), w.What, w.Severity, w.Confidence), nil
		}
	}
	return nil, core.ErrNoIssue
}

func rsaKeyBits(expr ast.Expr, c *core.Context) (int64, bool) {
	if tv, ok := c.Info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.Int {
		return constant.Int64Val(tv.Value)
	}
	bits, err := core.GetInt(expr)
	return bits, err == nil
}

func newWeakKeyStrength(id string, _ core.Config) (core.Rule, []ast.Node) {
	bits := 2048
	rule := &weakKeyStrength{
		callListRule: newCallListRule(id, fmt.Sprintf("RSA keys should be at least %d bits", bits), issue.Medium, issue.High),
		bits:         bits,
	}
	rule.Add("crypto/rsa", "GenerateKey")
	return rule, []ast.Node{(*ast.CallExpr)(nil)}
}
