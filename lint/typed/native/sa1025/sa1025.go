// Package sa1025 is staticcheck's SA1025: it is not possible to use (*time.Timer).Reset's return value correctly.
package sa1025

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a call to (*time.Timer).Reset whose result decides a branch that receives from a time channel.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1025",
	Doc:      "It is not possible to use (*time.Timer).Reset's return value correctly",
	URL:      "https://staticcheck.dev/docs/checks/#SA1025",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, block := range fn.Blocks {
			for _, ins := range block.Instrs {
				call, ok := ins.(*ir.Call)
				if !ok || !irutil.IsCallTo(call.Common(), "(*time.Timer).Reset") {
					continue
				}
				refs := call.Referrers()
				if refs == nil {
					continue
				}
				for _, ref := range *refs {
					if ifstmt, ok := ref.(*ir.If); ok && drains(ifstmt) {
						irreport.Report(pass, call, "it is not possible to use Reset's return value correctly, as there is a race condition between draining the channel and the new timer expiring")
					}
				}
			}
		}
	}
	return nil, nil
}

func drains(ifstmt *ir.If) bool {
	found := false
	for _, succ := range ifstmt.Block().Succs {
		if len(succ.Preds) != 1 {
			continue
		}
		irutil.Walk(succ, func(b *ir.BasicBlock) bool {
			if !succ.Dominates(b) {
				return false
			}
			for _, ins := range b.Instrs {
				if ins, ok := ins.(*ir.Recv); ok && types.TypeString(ins.Chan.Type(), nil) == "<-chan time.Time" {
					found = true
					return false
				}
			}
			return true
		})
	}
	return found
}
