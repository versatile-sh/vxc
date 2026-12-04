// Package sa6001 is staticcheck's SA6001 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR: a conversion of a byte
// slice to a string that only indexes a map.
package sa6001

import (
	"go/ast"
	"go/types"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
)

// Analyzer reports the conversion of a byte slice to a string whose only uses are map lookups indexed by an identifier.
var Analyzer = &analysis.Analyzer{
	Name:     "SA6001",
	Doc:      "Missing an optimization opportunity when indexing maps by byte slices",
	URL:      "https://staticcheck.dev/docs/checks/#SA6001",
	Requires: []*analysis.Analyzer{buildir.Analyzer},
	Run:      run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
		insLoop:
			for _, ins := range b.Instrs {
				var fromType types.Type
				var toType types.Type

				switch ins := ins.(type) {
				case *ir.Convert:
					fromType = ins.X.Type()
					toType = ins.Type()
				case *ir.MultiConvert:
					fromType = ins.X.Type()
					toType = ins.Type()
				default:
					continue
				}
				if toType != types.Universe.Lookup("string").Type() {
					continue
				}
				tset := typeutil.NewTypeSet(fromType)
				if !tset.Any(func(term *types.Term) bool {
					s, ok := term.Type().Underlying().(*types.Slice)
					return ok && s.Elem().Underlying() == types.Universe.Lookup("byte").Type()
				}) {
					continue
				}
				refs := ins.Referrers()
				anyUses := false
				for _, ref := range *refs {
					switch ref := ref.(type) {
					case *ir.MapLookup:
						anyUses = true
						if src, ok := ref.Source().(*ast.IndexExpr); ok {
							if _, ok := src.Index.(*ast.Ident); !ok {
								continue insLoop
							}
						} else {
							continue insLoop
						}
					default:
						continue insLoop
					}
				}

				if !anyUses {
					continue
				}
				irreport.Report(pass, ins, "m[string(key)] would be more efficient than k := string(key); m[k]")
			}
		}
	}
	return nil, nil
}
