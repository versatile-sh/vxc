// Package canonicalheader is vxc's own port of golangci-lint's canonicalheader linter, with the same findings and
// suggested fixes as the hosted one.
package canonicalheader

import (
	"fmt"
	"go/ast"
	"go/types"
	"net/http"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// Analyzer is canonicalheader with golangci-lint's default settings.
var Analyzer = New(typedapi.CanonicalheaderSettings{UseDefaultExclusions: true})

// New returns the analyzer for the settings, with the findings of the hosted canonicalheader for them.
func New(s typedapi.CanonicalheaderSettings) *analysis.Analyzer {
	c := canonicalHeader{useDefaultExclusion: s.UseDefaultExclusions, exclusions: exclusionList(s.Exclusions)}
	return &analysis.Analyzer{
		Name:     "canonicalheader",
		Doc:      "canonicalheader checks whether net/http.Header uses canonical header",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      c.run,
	}
}

// Configure builds the analyzer from a linters.settings.canonicalheader entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeCanonicalheader(m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

type canonicalHeader struct {
	useDefaultExclusion bool
	exclusions          []string
}

type argumenter interface {
	diagnostic(canonicalHeader string) analysis.Diagnostic
	value() string
}

func exclusionList(names []string) []string {
	var out []string
	for _, name := range strings.Split(strings.Join(names, ","), ",") {
		if name = strings.TrimSpace(name); name != "" {
			out = append(out, name)
		}
	}
	return out
}

func (c canonicalHeader) buildExclusions() map[string]string {
	var defaults map[string]string
	if c.useDefaultExclusion {
		defaults = initialism()
	}
	result := make(map[string]string, len(c.exclusions)+len(defaults))
	for canonical, noCanonical := range defaults {
		result[canonical] = noCanonical
	}
	for _, ex := range c.exclusions {
		result[http.CanonicalHeaderKey(ex)] = ex
	}
	return result
}

func (c canonicalHeader) run(pass *analysis.Pass) (any, error) {
	insp, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, fmt.Errorf("want %T, got %T", insp, pass.ResultOf[inspect.Analyzer])
	}
	exclusions := c.buildExclusions()
	insp.Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		callExp, ok := n.(*ast.CallExpr)
		if !ok {
			return
		}
		gotType, gotMethodName, ok := receiver(pass.TypesInfo, callExp)
		if !ok || !isHTTPHeader(gotType) || !isValidMethod(gotMethodName) || len(callExp.Args) == 0 {
			return
		}
		arg, ok := headerArgument(pass.TypesInfo, callExp.Args[0])
		if !ok {
			return
		}
		canonical := canonicalHeaderKey(arg.value(), exclusions)
		if arg.value() == canonical {
			return
		}
		pass.Report(arg.diagnostic(canonical))
	})
	return nil, nil
}

func receiver(info *types.Info, callExp *ast.CallExpr) (types.Type, string, bool) {
	switch t := typeutil.Callee(info, callExp).(type) {
	case *types.Func:
		signature, ok := t.Type().(*types.Signature)
		if !ok || signature.Recv() == nil {
			return nil, "", false
		}
		sel, ok := callExp.Fun.(*ast.SelectorExpr)
		if !ok || sel.Sel == nil {
			return nil, "", false
		}
		return signature.Recv().Type(), sel.Sel.Name, true
	case *types.Var:
		return varReceiver(info, callExp)
	default:
		return nil, "", false
	}
}

func varReceiver(info *types.Info, callExp *ast.CallExpr) (types.Type, string, bool) {
	ident, ok := callExp.Fun.(*ast.Ident)
	if !ok || ident.Obj == nil {
		return nil, "", false
	}
	assign, ok := ident.Obj.Decl.(*ast.AssignStmt)
	if !ok {
		return nil, "", false
	}
	index := -1
	for i, lh := range assign.Lhs {
		if id, ok := lh.(*ast.Ident); ok && id.Name == ident.Name {
			index = i
		}
	}
	if index == -1 || len(assign.Rhs) <= index {
		return nil, "", false
	}
	sel, ok := assign.Rhs[index].(*ast.SelectorExpr)
	if !ok || sel.Sel == nil {
		return nil, "", false
	}
	recv, ok := sel.X.(*ast.Ident)
	if !ok {
		return nil, "", false
	}
	obj := info.ObjectOf(recv)
	if obj == nil {
		return nil, "", false
	}
	return obj.Type(), sel.Sel.Name, true
}

func headerArgument(info *types.Info, arg ast.Expr) (argumenter, bool) {
	for {
		c, ok := arg.(*ast.CallExpr)
		if !ok {
			break
		}
		if len(c.Args) == 0 {
			return nil, false
		}
		f, ok := c.Fun.(*ast.Ident)
		if !ok {
			break
		}
		obj := info.ObjectOf(f)
		if obj == nil {
			break
		}
		if _, ok := obj.Type().(*types.Signature); ok {
			return nil, false
		}
		arg = c.Args[0]
	}
	switch t := arg.(type) {
	case *ast.BasicLit:
		lit, ok := newLiteralString(t)
		return lit, ok
	case *ast.Ident:
		c, ok := newConstantKey(info, t)
		return c, ok
	default:
		return nil, false
	}
}

func canonicalHeaderKey(s string, m map[string]string) string {
	canonical := http.CanonicalHeaderKey(s)
	if wellKnown, ok := m[canonical]; ok {
		return wellKnown
	}
	return canonical
}

func isValidMethod(name string) bool {
	switch name {
	case "Get", "Set", "Add", "Del", "Values":
		return true
	default:
		return false
	}
}

func isHTTPHeader(t types.Type) bool {
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return false
	}
	obj := named.Obj()
	if obj == nil || obj.Pkg() == nil {
		return false
	}
	return obj.Pkg().Path() == "net/http" && obj.Name() == "Header"
}
