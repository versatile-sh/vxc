// Package sa4020 is staticcheck's SA4020: a case of a type switch that an earlier interface case always takes first.
package sa4020

import (
	"fmt"
	"go/ast"
	"go/types"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/rule"
)

// Analyzer reports a case clause of a type switch, up to its colon, for each earlier clause that lists an interface
// one of its types implements.
var Analyzer = rule.Typed{
	Name:     "SA4020",
	Doc:      "Unreachable case clause in a type switch",
	URL:      "https://staticcheck.dev/docs/checks/#SA4020",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}.Analyzer()

type clause struct {
	cc    *ast.CaseClause
	types []types.Type
}

func subsumes(t, v types.Type) bool {
	if _, ok := t.(*types.TypeParam); ok {
		return false
	}
	iface, ok := t.Underlying().(*types.Interface)
	return ok && types.Implements(v, iface)
}

func subsumesAny(ts, vs []types.Type) (types.Type, types.Type, bool) {
	for _, t := range ts {
		for _, v := range vs {
			if subsumes(t, v) {
				return t, v, true
			}
		}
	}
	return nil, nil, false
}

func run(pass *rule.Pass) error {
	pass.Result(inspect.Analyzer).(*inspector.Inspector).Preorder([]ast.Node{(*ast.TypeSwitchStmt)(nil)}, func(n ast.Node) {
		ts := n.(*ast.TypeSwitchStmt)
		ccs := make([]clause, 0, len(ts.Body.List))
		for _, stmt := range ts.Body.List {
			cc, _ := stmt.(*ast.CaseClause)
			if len(cc.List) == 0 {
				continue
			}
			list := make([]types.Type, 0, len(cc.List))
			for _, expr := range cc.List {
				if t := pass.TypesInfo.TypeOf(expr); t != types.Typ[types.UntypedNil] {
					list = append(list, t)
				}
			}
			ccs = append(ccs, clause{cc: cc, types: list})
		}
		if len(ccs) <= 1 {
			return
		}
		for i, cc := range ccs[:len(ccs)-1] {
			for _, next := range ccs[i+1:] {
				if t, v, yes := subsumesAny(cc.types, next.types); yes {
					pass.Report(rule.Diagnostic{Pos: next.cc.Pos(), End: next.cc.Colon + 1,
						Message: fmt.Sprintf("unreachable case clause: %s will always match before %s", t.String(), v.String())})
				}
			}
		}
	})
	return nil
}
