// Package sa4005 is staticcheck's SA4005 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a store to a field of a
// value receiver that is never read afterwards.
package sa4005

import (
	"fmt"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a store to a first-level field of a struct value receiver that no load of the field, or of the
// whole receiver, can observe.
var Analyzer = &analysis.Analyzer{
	Name:     "SA4005",
	Doc:      "Field assignment that will never be observed. Did you mean to use a pointer receiver?",
	URL:      "https://staticcheck.dev/docs/checks/#SA4005",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	irpkg := pass.ResultOf[buildir.Analyzer].(*buildir.IR)
fnLoop:
	for _, fn := range irpkg.SrcFuncs {
		if recv := fn.Signature.Recv(); recv == nil {
			continue
		} else if _, ok := recv.Type().Underlying().(*types.Struct); !ok {
			continue
		}

		recv := fn.Params[0]
		refs := *recv.Referrers()
		if len(refs) != 1 {
			continue
		}
		store, ok := refs[0].(*ir.Store)
		if !ok {
			continue
		}
		alloc, ok := store.Addr.(*ir.Alloc)
		if !ok || alloc.Heap {
			continue
		}

		reads := map[int][]ir.Instruction{}
		writes := map[int][]ir.Instruction{}
		for _, ref := range *alloc.Referrers() {
			switch ref := ref.(type) {
			case *ir.FieldAddr:
				for _, refref := range *ref.Referrers() {
					switch refref.(type) {
					case *ir.Store:
						writes[ref.Field] = append(writes[ref.Field], refref)
					case *ir.Load:
						reads[ref.Field] = append(reads[ref.Field], refref)
					default:
						continue
					}
				}
			case *ir.Store:
				if ref != store {
					continue fnLoop
				}
			case *ir.Load:
				for i := 0; i < recv.Type().Underlying().(*types.Struct).NumFields(); i++ {
					reads[i] = append(reads[i], ref)
				}
			default:
				continue fnLoop
			}
		}

		offset := func(instr ir.Instruction) int {
			for i, other := range instr.Block().Instrs {
				if instr == other {
					return i
				}
			}
			panic("couldn't find instruction in its block")
		}

		for field, ws := range writes {
			rs := reads[field]
		wLoop:
			for _, w := range ws {
				for _, r := range rs {
					if w.Block() == r.Block() {
						if offset(r) > offset(w) {
							continue wLoop
						}
					} else if irutil.Reachable(w.Block(), r.Block()) {
						continue wLoop
					}
				}
				fieldName := recv.Type().Underlying().(*types.Struct).Field(field).Name()
				irreport.Report(pass, w, fmt.Sprintf("ineffective assignment to field %s.%s", recv.Type().(interface{ Obj() *types.TypeName }).Obj().Name(), fieldName))
			}
		}
	}
	return nil, nil
}
