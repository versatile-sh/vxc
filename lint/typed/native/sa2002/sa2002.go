// Package sa2002 is staticcheck's SA2002 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a goroutine that calls
// a testing method that must run in the test's goroutine.
package sa2002

import (
	"fmt"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a go statement whose function calls FailNow, Fatal, Fatalf, SkipNow, Skip or Skipf of testing.T or
// testing.B, with each such call as related information.
var Analyzer = &analysis.Analyzer{
	Name:     "SA2002",
	Doc:      "Called testing.T.FailNow or SkipNow in a goroutine, which isn't allowed",
	URL:      "https://staticcheck.dev/docs/checks/#SA2002",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, block := range fn.Blocks {
			for _, ins := range block.Instrs {
				gostmt, ok := ins.(*ir.Go)
				if !ok {
					continue
				}
				var fn *ir.Function
				switch val := gostmt.Call.Value.(type) {
				case *ir.Function:
					fn = val
				case *ir.MakeClosure:
					fn = val.Fn.(*ir.Function)
				default:
					continue
				}
				if fn.Blocks == nil {
					continue
				}
				for _, block := range fn.Blocks {
					for _, ins := range block.Instrs {
						call, ok := ins.(*ir.Call)
						if !ok {
							continue
						}
						if call.Call.IsInvoke() {
							continue
						}
						callee := call.Call.StaticCallee()
						if callee == nil {
							continue
						}
						recv := callee.Signature.Recv()
						if recv == nil {
							continue
						}
						if !typeutil.IsPointerToTypeWithName(recv.Type(), "testing.common") {
							continue
						}
						fn, ok := call.Call.StaticCallee().Object().(*types.Func)
						if !ok {
							continue
						}
						name := fn.Name()
						switch name {
						case "FailNow", "Fatal", "Fatalf", "SkipNow", "Skip", "Skipf":
						default:
							continue
						}
						var related []analysis.RelatedInformation
						if r, ok := irreport.Related(call, fmt.Sprintf("call to T.%s", name)); ok {
							related = append(related, r)
						}
						irreport.Report(pass, gostmt, fmt.Sprintf("the goroutine calls T.%s, which must be called in the same goroutine as the test", name), related...)
					}
				}
			}
		}
	}
	return nil, nil
}
