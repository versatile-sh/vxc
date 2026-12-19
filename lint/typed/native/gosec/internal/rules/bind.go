package rules

import (
	"go/ast"
	"go/constant"
	"go/token"
	"regexp"

	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/core"
	"github.com/versatile-sh/vxc/lint/typed/native/gosec/internal/issue"
)

type bindsToAllNetworkInterfaces struct {
	callListRule
	pattern *regexp.Regexp
}

func (r *bindsToAllNetworkInterfaces) Match(n ast.Node, c *core.Context) (*issue.Issue, error) {
	callExpr := r.calls.ContainsPkgCallExpr(n, c, false)
	if callExpr == nil {
		return nil, core.ErrNoIssue
	}
	if len(callExpr.Args) > 1 {
		for _, value := range listenAddressValues(callExpr.Args[1], c) {
			if r.pattern.MatchString(value) {
				return c.NewIssue(n, r.ID(), r.What, r.Severity, r.Confidence), nil
			}
		}
	} else if len(callExpr.Args) > 0 {
		values := core.GetCallStringArgsValues(callExpr.Args[0], c)
		for _, value := range values {
			if r.pattern.MatchString(value) {
				return c.NewIssue(n, r.ID(), r.What, r.Severity, r.Confidence), nil
			}
		}
	}
	return nil, core.ErrNoIssue
}

func listenAddressValues(expr ast.Expr, c *core.Context) []string {
	if tv, ok := c.Info.Types[expr]; ok && tv.Value != nil && tv.Value.Kind() == constant.String {
		return []string{constant.StringVal(tv.Value)}
	}
	switch e := expr.(type) {
	case *ast.Ident:
		return core.GetIdentStringValues(e)
	case *ast.ParenExpr:
		return listenAddressValues(e.X, c)
	case *ast.BinaryExpr:
		if e.Op == token.ADD {
			return listenAddressValues(e.X, c)
		}
	}
	return nil
}

func newBindsToAllNetworkInterfaces(id string, _ core.Config) (core.Rule, []ast.Node) {
	rule := &bindsToAllNetworkInterfaces{
		callListRule: newCallListRule(id, "Binds to all network interfaces", issue.Medium, issue.High),
		pattern:      core.MustCompile(`^(0\.0\.0\.0|\[::\]|:).*$`),
	}
	rule.Add("net", "Listen").Add("crypto/tls", "Listen")
	return rule, []ast.Node{(*ast.CallExpr)(nil)}
}
