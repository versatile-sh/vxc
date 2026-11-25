// Package sa1016 is staticcheck's SA1016: signal.Notify, Ignore or Reset of a signal no process can trap.
package sa1016

import (
	"fmt"
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports os.Kill, syscall.SIGKILL and syscall.SIGSTOP among the arguments of signal.Ignore, Notify and
// Reset, with fixes that remove the signal or, for a kill without SIGTERM beside it, replace it with syscall.SIGTERM.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1016",
	Doc:      "Trapping a signal that cannot be trapped",
	URL:      "https://staticcheck.dev/docs/checks/#SA1016",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var trap = check.NewSymbols("os/signal.Ignore", "os/signal.Notify", "os/signal.Reset")

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "os/signal")) || !check.Visible(pass, "os/signal") {
		return nil, nil
	}
	info := pass.TypesInfo
	isSignal := func(expr ast.Expr, name string) bool {
		sel, ok := expr.(*ast.SelectorExpr)
		return ok && check.SelectorName(info, sel) == name
	}
	unconverted := func(arg ast.Expr) ast.Expr {
		if conv, ok := arg.(*ast.CallExpr); ok && isSignal(conv.Fun, "os.Signal") {
			return conv.Args[0]
		}
		return arg
	}
	render := func(n ast.Node) string { return check.Render(pass.Fset, n) }
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if trap.Of(info, call.Fun) == "" || typeutil.Callee(info, call) != check.Func(info, call.Fun) {
			return
		}
		hasSigterm := false
		for _, arg := range call.Args {
			if isSignal(unconverted(arg), "syscall.SIGTERM") {
				hasSigterm = true
				break
			}
		}
		without := func(i int) *ast.CallExpr {
			args := make([]ast.Expr, 0, len(call.Args))
			for j, a := range call.Args {
				if i != j {
					args = append(args, a)
				}
			}
			ncall := *call
			ncall.Args = args
			return &ncall
		}
		replace := func(n ast.Node) []analysis.TextEdit {
			return []analysis.TextEdit{{Pos: call.Pos(), End: call.End(), NewText: []byte(render(n))}}
		}
		for i, arg := range call.Args {
			arg = unconverted(arg)
			if isSignal(arg, "os.Kill") || isSignal(arg, "syscall.SIGKILL") {
				var fixes []analysis.SuggestedFix
				if !hasSigterm {
					args := make([]ast.Expr, len(call.Args))
					for j, a := range call.Args {
						if i == j {
							args[j] = &ast.SelectorExpr{X: &ast.Ident{Name: "syscall"}, Sel: &ast.Ident{Name: "SIGTERM"}}
						} else {
							args[j] = a
						}
					}
					ncall := *call
					ncall.Args = args
					fixes = append(fixes, analysis.SuggestedFix{Message: fmt.Sprintf("Use syscall.SIGTERM instead of %s", render(arg)), TextEdits: replace(&ncall)})
				}
				fixes = append(fixes, analysis.SuggestedFix{Message: fmt.Sprintf("Remove %s from list of arguments", render(arg)), TextEdits: replace(without(i))})
				pass.Report(analysis.Diagnostic{Pos: arg.Pos(), End: arg.End(),
					Message: fmt.Sprintf("%s cannot be trapped (did you mean syscall.SIGTERM?)", render(arg)), SuggestedFixes: fixes})
			}
			if isSignal(arg, "syscall.SIGSTOP") {
				pass.Report(analysis.Diagnostic{Pos: arg.Pos(), End: arg.End(), Message: "syscall.SIGSTOP cannot be trapped",
					SuggestedFixes: []analysis.SuggestedFix{{Message: "Remove syscall.SIGSTOP from list of arguments", TextEdits: replace(without(i))}}})
			}
		}
	})
	return nil, nil
}
