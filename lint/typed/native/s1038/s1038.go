// Package s1038 is staticcheck's S1038: a formatted string printed through fmt.Sprintf where a Printf-style function does it.
package s1038

import (
	"fmt"
	"go/ast"
	"go/types"
	"maps"
	"slices"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports fmt.Print(fmt.Sprintf(...)) and the log, *log.Logger and testing calls of the same shape.
var Analyzer = &analysis.Analyzer{
	Name:     "S1038",
	Doc:      "Unnecessarily complex way of printing formatted string",
	URL:      "https://staticcheck.dev/docs/checks/#S1038",
	Requires: []*analysis.Analyzer{inspect.Analyzer},
	Run:      run,
}

var sprintf = check.NewSymbols("fmt.Sprintf")

type printer struct {
	args    int
	newline bool
}

var printers = map[string]printer{
	"fmt.Print":    {args: 1},
	"fmt.Sprint":   {args: 1},
	"fmt.Println":  {args: 1, newline: true},
	"fmt.Sprintln": {args: 1, newline: true},
	"fmt.Fprint":   {args: 2},
	"fmt.Fprintln": {args: 2, newline: true},
}

type alternative struct{ recv, name string }

var alternatives = map[string]alternative{
	"(*testing.common).Error": {"(*testing.common)", "Errorf"},
	"(testing.TB).Error":      {"(testing.TB)", "Errorf"},
	"(*testing.common).Fatal": {"(*testing.common)", "Fatalf"},
	"(testing.TB).Fatal":      {"(testing.TB)", "Fatalf"},
	"(*testing.common).Log":   {"(*testing.common)", "Logf"},
	"(testing.TB).Log":        {"(testing.TB)", "Logf"},
	"(*testing.common).Skip":  {"(*testing.common)", "Skipf"},
	"(testing.TB).Skip":       {"(testing.TB)", "Skipf"},
	"(*log.Logger).Fatal":     {"(*log.Logger)", "Fatalf"},
	"(*log.Logger).Fatalln":   {"(*log.Logger)", "Fatalf"},
	"(*log.Logger).Panic":     {"(*log.Logger)", "Panicf"},
	"(*log.Logger).Panicln":   {"(*log.Logger)", "Panicf"},
	"(*log.Logger).Print":     {"(*log.Logger)", "Printf"},
	"(*log.Logger).Println":   {"(*log.Logger)", "Printf"},
	"log.Fatal":               {"", "log.Fatalf"},
	"log.Fatalln":             {"", "log.Fatalf"},
	"log.Panic":               {"", "log.Panicf"},
	"log.Panicln":             {"", "log.Panicf"},
	"log.Print":               {"", "log.Printf"},
	"log.Println":             {"", "log.Printf"},
}

var methods = map[string]bool{"Error": true, "Fatal": true, "Fatalln": true, "Log": true, "Panic": true, "Panicln": true, "Print": true, "Println": true, "Skip": true}

var callees = check.SymbolsOf(func() []string {
	return slices.Concat(slices.Collect(maps.Keys(printers)), slices.Collect(maps.Keys(alternatives)))
})

func run(pass *analysis.Pass) (any, error) {
	if check.Rejects(!check.Imports(pass.Pkg, "fmt")) || !check.Visible(pass, "fmt") {
		return nil, nil
	}
	r := check.NewReporter(pass)
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder([]ast.Node{(*ast.CallExpr)(nil)}, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if len(call.Args) == 0 {
			return
		}
		inner := sprintf.Calls(pass.TypesInfo, call.Args[len(call.Args)-1])
		if inner == nil {
			return
		}
		callee := callees.Of(pass.TypesInfo, call.Fun)
		if callee == "" {
			return
		}
		printed(r, call, inner, callee)
		method(pass, r, call, callee)
		logged(r, call, callee)
	})
	return nil, nil
}

func printed(r *check.Reporter, call, inner *ast.CallExpr, callee string) {
	p, ok := printers[callee]
	if !ok || len(call.Args) != p.args || len(inner.Args) == 0 {
		return
	}
	name := callee[len("fmt."):]
	if !p.newline {
		r.ReportHandwritten(call, fmt.Sprintf("should use fmt.%sf instead of fmt.%s(fmt.Sprintf(...))", name, name))
		return
	}
	if _, ok := ast.Unparen(inner.Args[0]).(*ast.BasicLit); !ok {
		return
	}
	r.ReportHandwritten(call, fmt.Sprintf("should use fmt.%sf instead of fmt.%s(fmt.Sprintf(...)) (but don't forget the newline)", name[:len(name)-2], name))
}

func method(pass *analysis.Pass, r *check.Reporter, call *ast.CallExpr, callee string) {
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || len(call.Args) != 1 || !methods[sel.Sel.Name] {
		return
	}
	alt, ok := alternatives[callee]
	if !ok {
		return
	}
	recv := ast.Unparen(sel.X)
	tv, ok := pass.TypesInfo.Types[recv]
	if !ok {
		return
	}
	obj, _, _ := types.LookupFieldOrMethod(tv.Type, tv.Addressable(), nil, alt.name)
	f, ok := obj.(*types.Func)
	if !ok || f.FullName() != alt.recv+"."+alt.name {
		return
	}
	better := &ast.SelectorExpr{X: recv, Sel: &ast.Ident{Name: alt.name}}
	r.Report(call, fmt.Sprintf("should use %s(...) instead of %s(fmt.Sprintf(...))", check.Render(pass.Fset, better), check.Render(pass.Fset, sel)))
}

func logged(r *check.Reporter, call *ast.CallExpr, callee string) {
	alt, ok := alternatives[callee]
	if !ok || alt.recv != "" || len(call.Args) != 1 {
		return
	}
	r.Report(call, fmt.Sprintf("should use %s(...) instead of %s(fmt.Sprintf(...))", alt.name, callee))
}
