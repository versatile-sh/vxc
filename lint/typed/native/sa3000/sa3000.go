// Package sa3000 is staticcheck's SA3000: a TestMain that runs the tests and does not call os.Exit, before go1.15.
package sa3000

import (
	"fmt"
	"go/ast"
	"go/types"
	"go/version"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a TestMain(m *testing.M) that calls m.Run and not os.Exit, for a standard library older than go1.15.
var Analyzer = &analysis.Analyzer{
	Name:     "SA3000",
	Doc:      "TestMain doesn't call os.Exit, hiding test failures",
	URL:      "https://staticcheck.dev/docs/checks/#SA3000",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func isTestMain(info *types.Info, decl *ast.FuncDecl) bool {
	if decl.Name.Name != "TestMain" || len(decl.Type.Params.List) != 1 {
		return false
	}
	arg := decl.Type.Params.List[0]
	if len(arg.Names) != 1 {
		return false
	}
	ptr, ok := types.Unalias(info.TypeOf(arg.Type)).(*types.Pointer)
	return ok && check.TypeNamed(ptr.Elem(), "testing.M")
}

func isExit(info *types.Info, call *ast.CallExpr) bool {
	fun := ast.Unparen(call.Fun)
	switch idx := fun.(type) {
	case *ast.IndexExpr:
		fun = idx.X
	case *ast.IndexListExpr:
		fun = idx.X
	}
	var obj types.Object
	switch fun := fun.(type) {
	case *ast.SelectorExpr:
		obj = info.ObjectOf(fun.Sel)
	case *ast.Ident:
		obj = info.ObjectOf(fun)
	}
	fn, ok := obj.(*types.Func)
	return ok && fn.Name() == "Exit" && fn.Signature().Recv() == nil && fn.Pkg() != nil && fn.Pkg().Path() == "os"
}

func declares(files []*ast.File) bool {
	for _, f := range files {
		for _, d := range f.Decls {
			if fn, ok := d.(*ast.FuncDecl); ok && fn.Name.Name == "TestMain" {
				return true
			}
		}
	}
	return false
}

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!declares(pass.Files)) {
		return nil, nil
	}
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	var (
		fnmain    ast.Node
		callsExit bool
		callsRun  bool
		arg       types.Object
	)
	fn := func(node ast.Node, push bool) bool {
		if !push {
			if fnmain != nil && node == fnmain {
				if !callsExit && callsRun {
					r.Report(fnmain, "TestMain should call os.Exit to set exit code")
				}
				fnmain = nil
				callsExit = false
				callsRun = false
				arg = nil
			}
			return true
		}
		switch node := node.(type) {
		case *ast.FuncDecl:
			if fnmain != nil {
				return true
			}
			if !isTestMain(info, node) {
				return false
			}
			if version.Compare(check.StdlibVersion(pass, node.Pos()), "go1.15") >= 0 {
				return false
			}
			fnmain = node
			arg = info.ObjectOf(node.Type.Params.List[0].Names[0])
			return true
		case *ast.CallExpr:
			if isExit(info, node) {
				callsExit = true
				return false
			}
			sel, ok := node.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok || arg != info.ObjectOf(ident) {
				return true
			}
			if sel.Sel.Name == "Run" {
				callsRun = true
				return false
			}
			return true
		default:
			panic(fmt.Sprintf("unexpected node %T", node))
		}
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Nodes([]ast.Node{(*ast.FuncDecl)(nil), (*ast.CallExpr)(nil)}, fn)
	return nil, nil
}
