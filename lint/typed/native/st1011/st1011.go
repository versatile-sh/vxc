// Package st1011 is staticcheck's ST1011: a time.Duration variable named with a unit suffix.
package st1011

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports a variable, field or parameter of type time.Duration or *time.Duration whose name ends in a unit
// such as Sec or Ms.
var Analyzer = &analysis.Analyzer{
	Name:     "ST1011",
	Doc:      "Poorly chosen name for variable of type time.Duration",
	URL:      "https://staticcheck.dev/docs/checks/#ST1011",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

func suffix(name string) string {
	for _, s := range [...]string{"Sec", "Secs", "Seconds", "Msec", "Msecs", "Milli", "Millis", "Milliseconds", "Usec", "Usecs", "Microseconds", "MS", "Ms"} {
		if strings.HasSuffix(name, s) {
			return s
		}
	}
	return ""
}

func run(pass *analysis.Pass) (any, error) {
	names := func(ids []*ast.Ident) {
		for _, id := range ids {
			if check.Rejects(suffix(id.Name) == "") {
				continue
			}
			if _, ok := pass.TypesInfo.Defs[id]; !ok {
				continue
			}
			t := pass.TypesInfo.TypeOf(id)
			if !check.TypeNamed(t, "time.Duration") {
				ptr, ok := types.Unalias(t).(*types.Pointer)
				if !ok || !check.TypeNamed(ptr.Elem(), "time.Duration") {
					continue
				}
			}
			if s := suffix(id.Name); s != "" {
				pass.Report(analysis.Diagnostic{Pos: id.Pos(), End: id.End(), Message: fmt.Sprintf("var %s is of type %v; don't use unit-specific suffix %q", id.Name, t, s)})
			}
		}
	}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.ValueSpec)(nil), (*ast.FieldList)(nil), (*ast.AssignStmt)(nil)}, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.ValueSpec:
			names(n.Names)
		case *ast.FieldList:
			for _, field := range n.List {
				names(field.Names)
			}
		case *ast.AssignStmt:
			if n.Tok != token.DEFINE {
				return
			}
			var ids []*ast.Ident
			for _, lhs := range n.Lhs {
				if id, ok := lhs.(*ast.Ident); ok {
					ids = append(ids, id)
				}
			}
			names(ids)
		}
	})
	return nil, nil
}
