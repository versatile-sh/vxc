// Package sa5010 is staticcheck's SA5010 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a type assertion from
// one interface to another whose method sets contradict each other.
package sa5010

import (
	"fmt"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports an assertion to an interface type that shares a method with the asserted value's method set under
// a signature the other's cannot be assigned to, and gives up on generic methods.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5010",
	Doc:      "Impossible type assertion",
	URL:      "https://staticcheck.dev/docs/checks/#SA5010",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	type entry struct {
		l, r *types.Func
	}

	msc := &pass.ResultOf[buildir.Analyzer].(*buildir.IR).Pkg.Prog.MethodSets
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
		instrLoop:
			for _, instr := range b.Instrs {
				assert, ok := instr.(*ir.TypeAssert)
				if !ok {
					continue
				}
				var wrong []entry
				left := assert.X.Type()
				right := assert.AssertedType
				righti, ok := right.Underlying().(*types.Interface)

				if !ok {
					continue
				}

				ms := msc.MethodSet(left)
				for mr := range righti.Methods() {
					sel := ms.Lookup(mr.Pkg(), mr.Name())
					if sel == nil {
						continue
					}
					ml := sel.Obj().(*types.Func)
					if ml.Origin() != ml || mr.Origin() != mr {
						continue instrLoop
					}
					if types.AssignableTo(ml.Type(), mr.Type()) {
						continue
					}

					wrong = append(wrong, entry{ml, mr})
				}

				if len(wrong) != 0 {
					var s strings.Builder
					fmt.Fprintf(&s, "impossible type assertion; %s and %s contradict each other:",
						types.TypeString(left, types.RelativeTo(pass.Pkg)),
						types.TypeString(right, types.RelativeTo(pass.Pkg)))
					for _, e := range wrong {
						fmt.Fprintf(&s, "\n\twrong type for %s method", e.l.Name())
						fmt.Fprintf(&s, "\n\t\thave %s", e.l.Type())
						fmt.Fprintf(&s, "\n\t\twant %s", e.r.Type())
					}
					irreport.Report(pass, assert, s.String())
				}
			}
		}
	}
	return nil, nil
}
