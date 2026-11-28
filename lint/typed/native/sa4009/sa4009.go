// Package sa4009 is staticcheck's SA4009: a function argument is overwritten before its first use.
package sa4009

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a parameter that no instruction reads and that an assignment in the body overwrites.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4009",
	Doc:      "A function argument is overwritten before its first use",
	URL:      "https://staticcheck.dev/docs/checks/#SA4009",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		if source := fn.Source(); source != nil {
			ast.Inspect(source, func(node ast.Node) bool {
				function(pass, fn, node)
				return true
			})
		}
	}
	return nil, nil
}

func function(pass *analysis.Pass, fn *ir.Function, node ast.Node) {
	var typ *ast.FuncType
	var body *ast.BlockStmt
	switch node := node.(type) {
	case *ast.FuncDecl:
		typ, body = node.Type, node.Body
	case *ast.FuncLit:
		typ, body = node.Type, node.Body
	}
	if body == nil || len(typ.Params.List) == 0 {
		return
	}
	for _, field := range typ.Params.List {
		for _, arg := range field.Names {
			overwritten(pass, fn, body, arg)
		}
	}
}

func overwritten(pass *analysis.Pass, fn *ir.Function, body *ast.BlockStmt, arg *ast.Ident) {
	obj := pass.TypesInfo.ObjectOf(arg)
	var irobj *ir.Parameter
	for _, param := range fn.Params {
		if param.Object() == obj {
			irobj = param
			break
		}
	}
	if irobj == nil {
		return
	}
	refs := irobj.Referrers()
	if refs == nil || len(*refs) != 0 {
		return
	}
	if assignment := assignmentTo(pass.TypesInfo, body, obj); assignment != nil {
		var related []analysis.RelatedInformation
		if r, ok := irreport.Related(assignment, fmt.Sprintf("assignment to %s", arg)); ok {
			related = append(related, r)
		}
		irreport.Report(pass, arg, fmt.Sprintf("argument %s is overwritten before first use", arg), related...)
	}
}

func assignmentTo(info *types.Info, body *ast.BlockStmt, obj types.Object) ast.Node {
	var assignment ast.Node
	ast.Inspect(body, func(node ast.Node) bool {
		if assignment != nil {
			return false
		}
		assign, ok := node.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for _, lhs := range assign.Lhs {
			if ident, ok := lhs.(*ast.Ident); ok && info.ObjectOf(ident) == obj {
				assignment = assign
				return false
			}
		}
		return true
	})
	return assignment
}
