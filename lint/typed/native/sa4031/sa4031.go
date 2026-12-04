// Package sa4031 is staticcheck's SA4031: checking a never-nil value against nil.
package sa4031

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"sort"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports an if condition that compares with nil a value that can never be nil: an allocation, a function
// or a closure, a slice or field address of one, or a phi of such values.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4031",
	Doc:      "Checking never-nil value against nil",
	URL:      "https://staticcheck.dev/docs/checks/#SA4031",
	Requires: []*analysis.Analyzer{buildir.Analyzer, inspect.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	irpkg := pass.ResultOf[buildir.Analyzer].(*buildir.IR).Pkg
	var path []ast.Node
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).WithStack([]ast.Node{(*ast.IfStmt)(nil)}, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return true
		}
		cond, ok := ast.Unparen(n.(*ast.IfStmt).Cond).(*ast.BinaryExpr)
		if !ok || (cond.Op != token.EQL && cond.Op != token.NEQ) || !check.Builtin(pass.TypesInfo, cond.Y, "nil") {
			return true
		}
		if addr, ok := ast.Unparen(cond.X).(*ast.UnaryExpr); ok && addr.Op == token.AND {
			return true
		}
		path = path[:0]
		for i := len(stack) - 1; i >= 0; i-- {
			path = append(path, stack[i])
		}
		if irfn := ir.EnclosingFunction(irpkg, path); irfn != nil {
			nilCheck(pass, irfn, cond)
		}
		return true
	})
	return nil, nil
}

type tracker struct {
	seen   map[ir.Value]struct{}
	values []ir.Value
}

func (t *tracker) neverNil(v ir.Value, track bool) bool {
	if _, ok := t.seen[v]; ok {
		return true
	}
	t.seen[v] = struct{}{}
	switch v := v.(type) {
	case *ir.MakeClosure, *ir.Function, *ir.MakeChan, *ir.MakeMap, *ir.MakeSlice, *ir.Alloc:
		if track {
			t.values = append(t.values, v)
		}
		return true
	case *ir.Slice:
		if track {
			t.values = append(t.values, v)
		}
		return t.neverNil(v.X, false)
	case *ir.FieldAddr:
		if track {
			t.values = append(t.values, v)
		}
		return t.neverNil(v.X, false)
	case *ir.Phi:
		for _, e := range v.Edges {
			if !t.neverNil(e, true) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

func nilCheck(pass *analysis.Pass, irfn *ir.Function, cond *ast.BinaryExpr) {
	lhs := ast.Unparen(cond.X)
	v, isAddr := irfn.ValueForExpr(lhs)
	if isAddr {
		return
	}
	t := &tracker{seen: map[ir.Value]struct{}{}}
	if !t.neverNil(v, true) {
		return
	}
	qualifier := "always"
	if cond.Op == token.EQL {
		qualifier = "never"
	}
	fallback := fmt.Sprintf("this nil check is %s true", qualifier)
	values := t.values
	sort.Slice(values, func(i, j int) bool { return values[i].Pos() < values[j].Pos() })

	ident, ok := lhs.(*ast.Ident)
	if !ok {
		plain(pass, cond, v, fallback)
		return
	}
	if _, ok := pass.TypesInfo.ObjectOf(ident).(*types.Var); !ok {
		plain(pass, cond, v, fallback)
		return
	}
	var related []analysis.RelatedInformation
	if v.Parent() == irfn {
		message := fmt.Sprintf("this is the value of %s", ident.Name)
		if len(values) != 1 {
			message = fmt.Sprintf("this is one of the value of %s", ident.Name)
		}
		for _, vv := range values {
			if r, ok := irreport.Related(vv, message); ok {
				related = append(related, r)
			}
		}
	}
	switch v.(type) {
	case *ir.MakeClosure, *ir.Function:
		irreport.Report(pass, cond, "the checked variable contains a function and is never nil; did you mean to call it?", related...)
	default:
		irreport.Report(pass, cond, fallback, related...)
	}
}

func plain(pass *analysis.Pass, cond *ast.BinaryExpr, v ir.Value, fallback string) {
	if _, ok := v.(*ir.Function); ok {
		irreport.Report(pass, cond, "functions are never nil; did you mean to call it?")
	} else {
		irreport.Report(pass, cond, fallback)
	}
}
