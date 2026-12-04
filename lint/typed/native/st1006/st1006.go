// Package st1006 is staticcheck's ST1006: a method receiver named self or this, or named as an underscore.
package st1006

import (
	"go/types"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, outside generated files, a method receiver of a package type named self or this, or named _.
var Analyzer = &analysis.Analyzer{
	Name: "ST1006",
	Doc:  "Poorly chosen receiver name",
	URL:  "https://staticcheck.dev/docs/checks/#ST1006",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		T, ok := scope.Lookup(name).(*types.TypeName)
		if !ok || T.IsAlias() {
			continue
		}
		for _, sel := range typeutil.IntuitiveMethodSet(T.Type(), nil) {
			recv := sel.Obj().(*types.Func).Type().(*types.Signature).Recv()
			if typeutil.Dereference(recv.Type()) != T.Type() || r.Generated(recv.Pos()) {
				continue
			}
			switch recv.Name() {
			case "self", "this":
				pass.Report(analysis.Diagnostic{Pos: recv.Pos(), Message: `receiver name should be a reflection of its identity; don't use generic names such as "this" or "self"`})
			case "_":
				pass.Report(analysis.Diagnostic{Pos: recv.Pos(), Message: "receiver name should not be an underscore, omit the name if it is unused"})
			}
		}
	}
	return nil, nil
}
