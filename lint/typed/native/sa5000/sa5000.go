// Package sa5000 is staticcheck's SA5000 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: an assignment to a nil
// map.
package sa5000

import (
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a map update whose map is the nil constant.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5000",
	Doc:      "Assignment to nil map",
	URL:      "https://staticcheck.dev/docs/checks/#SA5000",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, block := range fn.Blocks {
			for _, ins := range block.Instrs {
				mu, ok := ins.(*ir.MapUpdate)
				if !ok {
					continue
				}
				c, ok := irutil.Flatten(mu.Map).(*ir.Const)
				if !ok {
					continue
				}
				if c.Value != nil {
					continue
				}
				irreport.Report(pass, mu, "assignment to nil map")
			}
		}
	}
	return nil, nil
}
