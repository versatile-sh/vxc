// Package sa5005 is staticcheck's SA5005: the finalizer references the finalized object, preventing garbage
// collection.
package sa5005

import (
	"fmt"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a call to runtime.SetFinalizer whose finalizer is a closure over the variable that holds the object.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5005",
	Doc:      "The finalizer references the finalized object, preventing garbage collection",
	URL:      "https://staticcheck.dev/docs/checks/#SA5005",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

const (
	objArg       = 0
	finalizerArg = 1
)

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				site, ok := instr.(ir.CallInstruction)
				if !ok {
					continue
				}
				if g := site.Common().StaticCallee(); g != nil {
					finalizer(pass, site, g)
				}
			}
		}
	}
	return nil, nil
}

func finalizer(pass *analysis.Pass, site ir.CallInstruction, callee *ir.Function) {
	if callee.RelString(nil) != "runtime.SetFinalizer" {
		return
	}
	arg0 := site.Common().Args[objArg]
	if iface, ok := arg0.(*ir.MakeInterface); ok {
		arg0 = iface.X
	}
	load, ok := arg0.(*ir.Load)
	if !ok {
		return
	}
	v, ok := load.X.(*ir.Alloc)
	if !ok {
		return
	}
	arg1 := site.Common().Args[finalizerArg]
	if iface, ok := arg1.(*ir.MakeInterface); ok {
		arg1 = iface.X
	}
	mc, ok := arg1.(*ir.MakeClosure)
	if !ok {
		return
	}
	for _, b := range mc.Bindings {
		if b == v {
			pos := irreport.DisplayPosition(pass.Fset, mc.Fn.Pos())
			irreport.Report(pass, site, fmt.Sprintf("the finalizer closes over the object, preventing the finalizer from ever running (at %s)", pos))
		}
	}
}
