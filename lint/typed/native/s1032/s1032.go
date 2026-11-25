// Package s1032 is staticcheck's S1032: sort.Sort on a slice wrapped in one of the sort package's own slice types.
package s1032

import (
	"go/ast"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports sort.Sort(sort.IntSlice(x)) and its float64 and string forms, in a function whose every sort.Sort
// call has one of those forms.
var Analyzer = &analysis.Analyzer{
	Name:     "S1032",
	Doc:      "Use sort.Ints(x), sort.Float64s(x), and sort.Strings(x)",
	URL:      "https://staticcheck.dev/docs/checks/#S1032",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var sorts = check.NewSymbols("sort.Sort")

func message(name string) string {
	switch name {
	case "sort.IntSlice":
		return "should use sort.Ints(...) instead of sort.Sort(sort.IntSlice(...))"
	case "sort.Float64Slice":
		return "should use sort.Float64s(...) instead of sort.Sort(sort.Float64Slice(...))"
	case "sort.StringSlice":
		return "should use sort.Strings(...) instead of sort.Sort(sort.StringSlice(...))"
	}
	return ""
}

type found struct {
	call    *ast.CallExpr
	in      ast.Node
	message string
}

func enclosing(c inspector.Cursor) []ast.Node {
	var out []ast.Node
	for p := c.Parent(); p.Node() != nil; p = p.Parent() {
		switch fn := p.Node().(type) {
		case *ast.FuncLit:
			out = append(out, fn)
		case *ast.FuncDecl:
			out = append(out, fn)
		}
	}
	return out
}

func run(pass *analysis.Pass) (any, error) {
	r := check.NewReporter(pass)
	var calls []found
	other := map[ast.Node]bool{}
	for c := range pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Root().Preorder((*ast.CallExpr)(nil)) {
		call := c.Node().(*ast.CallExpr)
		if sorts.Of(pass.TypesInfo, call.Fun) == "" {
			continue
		}
		fns := enclosing(c)
		if len(fns) == 0 {
			continue
		}
		text := ""
		if conv, ok := call.Args[0].(*ast.CallExpr); ok {
			if sel, ok := conv.Fun.(*ast.SelectorExpr); ok {
				text = message(check.SelectorName(pass.TypesInfo, sel))
			}
		}
		if text != "" {
			calls = append(calls, found{call, fns[0], text})
			continue
		}
		for _, fn := range fns {
			other[fn] = true
		}
	}
	for _, f := range calls {
		if !other[f.in] {
			r.ReportHandwritten(f.call, f.message)
		}
	}
	return nil, nil
}
