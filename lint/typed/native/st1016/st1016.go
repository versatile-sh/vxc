// Package st1016 is staticcheck's ST1016: the methods of one type that name their receivers differently.
package st1016

import (
	"fmt"
	"go/types"
	"sort"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports, at the first method of a package type, the receiver names the type's methods use when they differ,
// skipping methods of generated files and receivers that are unnamed or named _.
var Analyzer = &analysis.Analyzer{
	Name: "ST1016",
	Doc:  "Use consistent method receiver names",
	URL:  "https://staticcheck.dev/docs/checks/#ST1016",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	scope := pass.Pkg.Scope()
	for _, name := range scope.Names() {
		names := map[string]int{}
		var firstFn *types.Func
		if T, ok := scope.Lookup(name).(*types.TypeName); ok && !T.IsAlias() {
			for _, sel := range typeutil.IntuitiveMethodSet(T.Type(), nil) {
				fn := sel.Obj().(*types.Func)
				recv := fn.Type().(*types.Signature).Recv()
				if r.Generated(recv.Pos()) || typeutil.Dereference(recv.Type()) != T.Type() {
					continue
				}
				if firstFn == nil {
					firstFn = fn
				}
				if recv.Name() != "" && recv.Name() != "_" {
					names[recv.Name()]++
				}
			}
		}
		if len(names) > 1 {
			var seen []string
			for name, count := range names {
				seen = append(seen, fmt.Sprintf("%dx %q", count, name))
			}
			sort.Strings(seen)
			pass.Report(analysis.Diagnostic{Pos: firstFn.Pos(), Message: fmt.Sprintf("methods on the same type should have the same receiver name (seen %s)", strings.Join(seen, ", "))})
		}
	}
	return nil, nil
}
