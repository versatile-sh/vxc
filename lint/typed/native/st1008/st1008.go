// Package st1008 is staticcheck's ST1008: an error result that is not the last one of a function's results.
package st1008

import (
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports the first error result, counted from the last, of a function with several results, unless the last
// result is an error, or a bool preceded by an error.
var Analyzer = &analysis.Analyzer{
	Name: "ST1008",
	Doc:  "A function's error value should be its last return value",
	URL:  "https://staticcheck.dev/docs/checks/#ST1008",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	errType := types.Universe.Lookup("error").Type()
	boolType := types.Universe.Lookup("bool").Type()
	for _, f := range pass.Files {
		ast.Inspect(f, func(n ast.Node) bool {
			var sig *types.Signature
			switch n := n.(type) {
			case *ast.FuncDecl:
				if n.Body == nil {
					return true
				}
				fn, ok := pass.TypesInfo.Defs[n.Name].(*types.Func)
				if !ok {
					return true
				}
				sig = fn.Type().(*types.Signature)
			case *ast.FuncLit:
				sig, _ = pass.TypesInfo.TypeOf(n).(*types.Signature)
			default:
				return true
			}
			if sig == nil {
				return true
			}
			checkResults(pass, sig.Results(), errType, boolType)
			return true
		})
	}
	return nil, nil
}

func checkResults(pass *analysis.Pass, rets *types.Tuple, errType, boolType types.Type) {
	if rets == nil || rets.Len() < 2 {
		return
	}
	last := types.Unalias(rets.At(rets.Len() - 1).Type())
	if last == errType {
		return
	}
	if last == boolType && types.Unalias(rets.At(rets.Len()-2).Type()) == errType {
		return
	}
	for i := rets.Len() - 2; i >= 0; i-- {
		if types.Unalias(rets.At(i).Type()) == errType {
			pass.Report(analysis.Diagnostic{Pos: rets.At(i).Pos(), Message: "error should be returned as the last argument"})
			return
		}
	}
}
