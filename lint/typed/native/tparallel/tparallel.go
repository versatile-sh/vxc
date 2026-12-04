// Package tparallel is the tparallel linter of github.com/moricho/tparallel, owned by vxc: inappropriate use of
// t.Parallel and t.Cleanup in test functions and their subtests, over the SSA input.
package tparallel

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/buildssa"
	"golang.org/x/tools/go/ssa"
)

// Analyzer reports the same findings as the hosted tparallel, over the same SSA input.
var Analyzer = &analysis.Analyzer{
	Name:     "tparallel",
	Doc:      "tparallel detects inappropriate usage of t.Parallel() method in your Go test codes.",
	URL:      "https://pkg.go.dev/github.com/moricho/tparallel",
	Run:      run,
	Requires: []*analysis.Analyzer{buildssa.Analyzer},
}

func run(pass *analysis.Pass) (any, error) {
	ssainput := pass.ResultOf[buildssa.Analyzer].(*buildssa.SSA)

	obj := objectOf(pass, "testing", "T")
	if obj == nil {
		return nil, nil
	}
	testTyp, testPkg := obj.Type(), obj.Pkg()

	p, _, _ := types.LookupFieldOrMethod(testTyp, true, testPkg, "Parallel")
	parallel, _ := p.(*types.Func)
	c, _, _ := types.LookupFieldOrMethod(testTyp, true, testPkg, "Cleanup")
	cleanup, _ := c.(*types.Func)

	testMap := testMapOf(ssainput, testTyp)
	for top, subs := range testMap {
		if len(subs) == 0 {
			continue
		}
		isParallelTop := isCalled(top, parallel)
		isParallelSub := false
		for _, sub := range subs {
			isParallelSub = isCalled(sub, parallel)
			if isParallelSub {
				break
			}
		}

		if isDeferCalled(top) {
			useCleanup := isCalled(top, cleanup)
			if isParallelSub && !useCleanup {
				pass.Reportf(top.Pos(), "%s should use t.Cleanup instead of defer", top.Name())
			}
		}

		if isParallelTop == isParallelSub {
			continue
		} else if isParallelSub {
			pass.Reportf(top.Pos(), "%s should call t.Parallel on the top level as well as its subtests", top.Name())
		} else if isParallelTop {
			pass.Reportf(top.Pos(), "%s's subtests should call t.Parallel", top.Name())
		}
	}

	return nil, nil
}

func objectOf(pass *analysis.Pass, pkg, name string) types.Object {
	if obj := lookupFromImports(pass.Pkg.Imports(), pkg, name); obj != nil {
		return obj
	}
	if removeVendor(pass.Pkg.Name()) != removeVendor(pkg) {
		return nil
	}
	return pass.Pkg.Scope().Lookup(name)
}

func lookupFromImports(imports []*types.Package, path, name string) types.Object {
	path = removeVendor(path)
	for _, imp := range imports {
		if path == removeVendor(imp.Path()) {
			return imp.Scope().Lookup(name)
		}
	}
	return nil
}

func removeVendor(path string) string {
	if i := strings.Index(path, "vendor/"); i >= 0 {
		return path[i+len("vendor/"):]
	}
	return path
}

func methodOf(typ types.Type, name string) *types.Func {
	switch typ := typ.(type) {
	case *types.Named:
		for i := range typ.NumMethods() {
			if f := typ.Method(i); f.Name() == name {
				return f
			}
		}
	case *types.Pointer:
		return methodOf(typ.Elem(), name)
	}
	return nil
}

func staticCallee(instr ssa.Instruction) *types.Func {
	call, ok := instr.(ssa.CallInstruction)
	if !ok {
		return nil
	}
	common := call.Common()
	if common == nil {
		return nil
	}
	callee := common.StaticCallee()
	if callee == nil {
		return nil
	}
	fn, _ := callee.Object().(*types.Func)
	return fn
}

func isCalled(f *ssa.Function, fn *types.Func) bool {
	for _, instr := range f.Blocks[0].Instrs {
		if _, ok := lookupCalled(instr, fn); ok || calls(instr, fn) {
			return true
		}
	}
	return false
}

func isDeferCalled(f *ssa.Function) bool {
	for _, block := range f.Blocks {
		for _, instr := range block.Instrs {
			if _, ok := instr.(*ssa.Defer); ok {
				return true
			}
		}
	}
	return false
}

func calls(instr ssa.Instruction, fn *types.Func) bool {
	callee := staticCallee(instr)
	return callee != nil && callee == fn
}

func lookupCalled(instr ssa.Instruction, fn *types.Func) ([]ssa.Instruction, bool) {
	var instrs []ssa.Instruction
	call, ok := instr.(ssa.CallInstruction)
	if !ok {
		return instrs, false
	}
	ssaCall := call.Value()
	if ssaCall == nil {
		return instrs, false
	}
	common := ssaCall.Common()
	if common == nil {
		return instrs, false
	}
	called := false
	if fnval, ok := common.Value.(*ssa.Function); ok {
		for _, block := range fnval.Blocks {
			for _, inner := range block.Instrs {
				if calls(inner, fn) {
					called = true
					instrs = append(instrs, inner)
				}
			}
		}
	}
	return instrs, called
}

func hasArgs(instr ssa.Instruction, typ types.Type) bool {
	call, ok := instr.(ssa.CallInstruction)
	if !ok {
		return false
	}
	ssaCall := call.Value()
	if ssaCall == nil {
		return false
	}
	for _, arg := range ssaCall.Call.Args {
		if types.Identical(arg.Type(), typ) {
			return true
		}
	}
	return false
}
