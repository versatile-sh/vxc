// Package s1017 is staticcheck's S1017: if strings.HasPrefix(s, p) { s = s[len(p):] }, which strings.TrimPrefix says
// in one call.
package s1017

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports an if statement that guards a trim or a replace by the test the trimming function makes itself,
// outside generated files.
var Analyzer = &analysis.Analyzer{
	Name:     "S1017",
	Doc:      "Replace manual trimming with strings.TrimPrefix",
	URL:      "https://staticcheck.dev/docs/checks/#S1017",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func callName(info *types.Info, call *ast.CallExpr) string {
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
		if b, ok := obj.(*types.Builtin); ok {
			return b.Name()
		}
	}
	fn, ok := obj.(*types.Func)
	if !ok {
		return ""
	}
	if fn.Signature().Recv() != nil {
		return "(" + types.TypeString(fn.Signature().Recv().Type(), nil) + ")." + fn.Name()
	}
	if fn.Pkg() == nil || fn.Pkg().Path() == "" {
		return fn.Name()
	}
	return fn.Pkg().Path() + "." + fn.Name()
}

func intValue(info *types.Info, e ast.Expr) (int64, bool) {
	tv := info.Types[e]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(tv.Value)
}

func stringValue(info *types.Info, e ast.Expr) (string, bool) {
	v := info.Types[e].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	return constant.StringVal(v), true
}

func run(pass *analysis.Pass) (any, error) {
	info := pass.TypesInfo
	r := check.NewReporter(pass)
	sameNonDynamic := func(node1, node2 ast.Node) bool {
		if reflect.TypeOf(node1) != reflect.TypeOf(node2) {
			return false
		}
		switch node1 := node1.(type) {
		case *ast.Ident:
			return info.ObjectOf(node1) == info.ObjectOf(node2.(*ast.Ident))
		case *ast.SelectorExpr, *ast.IndexExpr, *ast.BasicLit:
			return check.Equal(node1, node2)
		}
		return false
	}

	isLenOnIdent := func(fn ast.Expr, ident ast.Expr) bool {
		call, ok := fn.(*ast.CallExpr)
		if !ok || callName(info, call) != "len" || len(call.Args) != 1 {
			return false
		}
		return sameNonDynamic(call.Args[0], ident)
	}

	seen := map[ast.Node]struct{}{}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.IfStmt)(nil)}, func(node ast.Node) {
		var pkg, fun string
		ifstmt := node.(*ast.IfStmt)
		if ifstmt.Init != nil {
			return
		}
		if ifstmt.Else != nil {
			seen[ifstmt.Else] = struct{}{}
			return
		}
		if _, ok := seen[ifstmt]; ok {
			return
		}
		if len(ifstmt.Body.List) != 1 {
			return
		}
		condCall, ok := ifstmt.Cond.(*ast.CallExpr)
		if !ok || check.Rejects(len(condCall.Args) != 2) {
			return
		}
		if sel, ok := ast.Unparen(condCall.Fun).(*ast.SelectorExpr); check.Rejects(ok && sel.Sel.Name != "HasPrefix" && sel.Sel.Name != "HasSuffix" && sel.Sel.Name != "Contains") {
			return
		}

		condCallName := callName(info, condCall)
		switch condCallName {
		case "strings.HasPrefix":
			pkg, fun = "strings", "HasPrefix"
		case "strings.HasSuffix":
			pkg, fun = "strings", "HasSuffix"
		case "strings.Contains":
			pkg, fun = "strings", "Contains"
		case "bytes.HasPrefix":
			pkg, fun = "bytes", "HasPrefix"
		case "bytes.HasSuffix":
			pkg, fun = "bytes", "HasSuffix"
		case "bytes.Contains":
			pkg, fun = "bytes", "Contains"
		default:
			return
		}

		assign, ok := ifstmt.Body.List[0].(*ast.AssignStmt)
		if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 {
			return
		}
		if !sameNonDynamic(condCall.Args[0], assign.Lhs[0]) {
			return
		}

		switch rhs := assign.Rhs[0].(type) {
		case *ast.CallExpr:
			if len(rhs.Args) < 2 || !sameNonDynamic(condCall.Args[0], rhs.Args[0]) || !sameNonDynamic(condCall.Args[1], rhs.Args[1]) {
				return
			}
			rhsName := callName(info, rhs)
			if condCallName == "strings.HasPrefix" && rhsName == "strings.TrimPrefix" ||
				condCallName == "strings.HasSuffix" && rhsName == "strings.TrimSuffix" ||
				condCallName == "strings.Contains" && rhsName == "strings.Replace" ||
				condCallName == "bytes.HasPrefix" && rhsName == "bytes.TrimPrefix" ||
				condCallName == "bytes.HasSuffix" && rhsName == "bytes.TrimSuffix" ||
				condCallName == "bytes.Contains" && rhsName == "bytes.Replace" {
				r.ReportHandwritten(ifstmt, fmt.Sprintf("should replace this if statement with an unconditional %s", rhsName))
			}
		case *ast.SliceExpr:
			slice := rhs
			if slice.Slice3 {
				return
			}
			if !sameNonDynamic(slice.X, condCall.Args[0]) {
				return
			}

			validateOffset := func(off ast.Expr) bool {
				switch off := off.(type) {
				case *ast.CallExpr:
					return isLenOnIdent(off, condCall.Args[1])
				case *ast.BasicLit:
					if pkg != "strings" {
						return false
					}
					if _, ok := condCall.Args[1].(*ast.BasicLit); !ok {
						return false
					}
					s, ok1 := stringValue(info, condCall.Args[1])
					n, ok2 := intValue(info, off)
					return ok1 && ok2 && n == int64(len(s))
				default:
					return false
				}
			}

			switch fun {
			case "HasPrefix":
				if slice.High != nil || !validateOffset(slice.Low) {
					return
				}
			case "HasSuffix":
				if slice.Low != nil {
					n, ok := intValue(info, slice.Low)
					if !ok || n != 0 {
						return
					}
				}
				index, ok := slice.High.(*ast.BinaryExpr)
				if !ok || index.Op != token.SUB || !isLenOnIdent(index.X, condCall.Args[0]) || !validateOffset(index.Y) {
					return
				}
			default:
				return
			}

			replacement := "TrimPrefix"
			if fun == "HasSuffix" {
				replacement = "TrimSuffix"
			}
			if r.Generated(ifstmt.Pos()) {
				return
			}
			pos, end := check.ShortRange(ifstmt)
			pass.Report(analysis.Diagnostic{Pos: pos, End: end, Message: fmt.Sprintf("should replace this if statement with an unconditional %s.%s", pkg, replacement)})
		}
	})
	return nil, nil
}
