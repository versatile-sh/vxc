// Package sa4017 is staticcheck's SA4017: the result of a call to a pure function is discarded.
package sa4017

import (
	"fmt"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/facts/purity"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports a call to a function without side effects whose return value nothing reads, outside test
// functions that take a *testing.B.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4017",
	Doc:      "Discarding the return values of a function without side effects, making the call pointless",
	URL:      "https://staticcheck.dev/docs/checks/#SA4017",
	Requires: []*analysis.Analyzer{buildir.Analyzer, purity.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	pure := pass.ResultOf[purity.Analyzer].(*purity.Lookup)
fnLoop:
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		if check.InTest(pass, fn.Pos()) {
			params := fn.Signature.Params()
			for param := range params.Variables() {
				if typeutil.IsPointerToTypeWithName(param.Type(), "testing.B") {
					continue fnLoop
				}
			}
		}
		for _, b := range fn.Blocks {
			for _, ins := range b.Instrs {
				ins, ok := ins.(*ir.Call)
				if !ok {
					continue
				}
				refs := ins.Referrers()
				if refs == nil || len(*refs) > 0 {
					continue
				}
				callee := ins.Common().StaticCallee()
				if callee == nil {
					continue
				}
				if callee.Object() == nil {
					continue
				}
				if pure.Pure(callee.Object().(*types.Func)) {
					if pass.Pkg.Path() == "fmt_test" && callee.Object().(*types.Func).FullName() == "fmt.Sprintf" {
						continue
					}
					irreport.Report(pass, ins, fmt.Sprintf("%s doesn't have side effects and its return value is ignored", callee.Object().Name()))
				}
			}
		}
	}
	return nil, nil
}
