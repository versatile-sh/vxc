// Package sa5007 is staticcheck's SA5007 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a function that calls
// itself on every path to an exit.
package sa5007

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a static call of a function to itself, other than in a go statement, whose block dominates every
// exit of the function.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5007",
	Doc:      "Infinite recursive call",
	URL:      "https://staticcheck.dev/docs/checks/#SA5007",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		eachCall(fn, func(site ir.CallInstruction, callee *ir.Function) {
			if callee != fn {
				return
			}
			if _, ok := site.(*ir.Go); ok {
				return
			}

			block := site.Block()
			for b := range fn.Exits() {
				if block.Dominates(b) {
					continue
				}
				return
			}
			irreport.Report(pass, site, "infinite recursive call")
		})
	}
	return nil, nil
}

func eachCall(fn *ir.Function, cb func(site ir.CallInstruction, callee *ir.Function)) {
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			if site, ok := instr.(ir.CallInstruction); ok {
				if g := site.Common().StaticCallee(); g != nil {
					cb(site, g)
				}
			}
		}
	}
}
