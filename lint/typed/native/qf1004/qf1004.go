// Package qf1004 is staticcheck's QF1004: strings.Replace and its relatives called with n == -1.
package qf1004

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a call of Replace, SplitN or SplitAfterN of strings or bytes whose last argument is -1, with the fix
// that calls ReplaceAll, Split or SplitAfter.
var Analyzer = &analysis.Analyzer{
	Name:     "QF1004",
	Doc:      "Use strings.ReplaceAll instead of strings.Replace with n == -1",
	URL:      "https://staticcheck.dev/docs/checks/#QF1004",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func replacement(name string) string {
	switch name {
	case "Replace":
		return "ReplaceAll"
	case "SplitN":
		return "Split"
	case "SplitAfterN":
		return "SplitAfter"
	}
	return ""
}

func run(pass *analysis.Pass) (any, error) {
	gate := map[string]bool{}
	for _, path := range []string{"strings", "bytes"} {
		gate[path] = !check.Rejects(!check.Imports(pass.Pkg, path)) && check.Visible(pass, path)
	}
	if !gate["strings"] && !gate["bytes"] {
		return nil, nil
	}
	info := pass.TypesInfo
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		name := check.Name(call.Fun)
		with := replacement(name)
		if check.Rejects(with == "" || len(call.Args) == 0) {
			return
		}
		fn, ok := typeutil.Callee(info, call).(*types.Func)
		if !ok || fn.Pkg() == nil || !gate[fn.Pkg().Path()] || fn.Pkg().Scope().Lookup(fn.Name()) != fn || check.Func(info, call.Fun) != fn {
			return
		}
		with = replacement(fn.Name())
		if with == "" {
			return
		}
		op, ok := call.Args[len(call.Args)-1].(*ast.UnaryExpr)
		if !ok || op.Op != token.SUB {
			return
		}
		if lit, ok := op.X.(*ast.BasicLit); !ok || lit.Value != "1" {
			return
		}
		full := fn.Pkg().Path() + "." + with
		pass.Report(analysis.Diagnostic{
			Pos: call.Fun.Pos(), End: call.Fun.End(),
			Message: fmt.Sprintf("could use %s instead", full),
			SuggestedFixes: []analysis.SuggestedFix{{
				Message: fmt.Sprintf("Use %s instead", full),
				TextEdits: []analysis.TextEdit{
					{Pos: call.Fun.Pos(), End: call.Fun.End(), NewText: []byte(full)},
					{Pos: op.Pos(), End: op.End()},
				},
			}},
		})
	})
	return nil, nil
}
