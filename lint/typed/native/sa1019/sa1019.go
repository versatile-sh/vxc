// Package sa1019 is staticcheck's SA1019: a deprecated function, variable, constant, field, type or package in use.
package sa1019

import (
	"fmt"
	"go/ast"
	"go/types"
	"go/version"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"github.com/versatile-sh/vxc/lint/typed/native/deprecated"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
)

// Analyzer reports the selectors, struct literal keys and imports that name something another package deprecated.
var Analyzer = &analysis.Analyzer{
	Name:     "SA1019",
	Doc:      "Using a deprecated function, variable, constant or field",
	URL:      "https://staticcheck.dev/docs/checks/#SA1019",
	Requires: []*analysis.Analyzer{inspect.Analyzer, deprecated.Analyzer},
	Run:      run,
}

const protobuf = "github.com/golang/protobuf/proto"

type checker struct {
	pass  *analysis.Pass
	r     *check.Reporter
	facts *deprecated.Lookup
	fn    types.Object
}

func run(pass *analysis.Pass) (any, error) {
	c := &checker{pass: pass, r: check.NewReporter(pass), facts: pass.ResultOf[deprecated.Analyzer].(*deprecated.Lookup)}
	kinds := []ast.Node{(*ast.File)(nil), (*ast.FuncDecl)(nil), (*ast.SelectorExpr)(nil), (*ast.CompositeLit)(nil), (*ast.ImportSpec)(nil)}
	pass.ResultOf[inspect.Analyzer].(*inspector.Inspector).Preorder(kinds, func(n ast.Node) {
		switch n := n.(type) {
		case *ast.File:
			c.fn = nil
		case *ast.FuncDecl:
			c.fn = pass.TypesInfo.ObjectOf(n.Name)
		case *ast.SelectorExpr:
			c.selector(n)
		case *ast.CompositeLit:
			c.literal(n)
		case *ast.ImportSpec:
			c.imported(n)
		}
	})
	return nil, nil
}

func related(user, used string) bool {
	return strings.TrimSuffix(user, "_test") == used || strings.TrimSuffix(user, ".test") == used ||
		strings.TrimSuffix(user, ".test") == strings.TrimSuffix(used, "_test")
}

func (c *checker) selector(sel *ast.SelectorExpr) {
	obj := c.pass.TypesInfo.ObjectOf(sel.Sel)
	if fn, ok := obj.(*types.Func); ok {
		obj = fn.Origin()
	}
	if obj.Pkg() == nil || obj.Pkg() == c.pass.Pkg {
		return
	}
	text, ok := c.facts.Object(obj)
	if !ok || related(c.pass.Pkg.Path(), obj.Pkg().Path()) {
		return
	}
	var at ast.Node = sel
	if c.pass.TypesInfo.Types[sel.X].IsType() {
		at = sel.Sel
	}
	c.report(text, at, check.SelectorName(c.pass.TypesInfo, sel), obj.Pkg().Path(), c.fn)
}

func (c *checker) literal(lit *ast.CompositeLit) {
	t := c.pass.TypesInfo.Types[lit.Type]
	if !t.IsType() {
		return
	}
	if _, ok := t.Type.Underlying().(*types.Struct); !ok {
		return
	}
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			return
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			return
		}
		c.selector(&ast.SelectorExpr{X: lit.Type, Sel: key})
	}
}

func (c *checker) imported(spec *ast.ImportSpec) {
	var pkg *types.Package
	if spec.Name != nil {
		pkg = c.pass.TypesInfo.ObjectOf(spec.Name).(*types.PkgName).Imported()
	} else {
		pkg = c.pass.TypesInfo.Implicits[spec].(*types.PkgName).Imported()
	}
	path := spec.Path.Value[1 : len(spec.Path.Value)-1]
	text, ok := c.facts.Package(pkg)
	if !ok || related(c.pass.Pkg.Path(), path) {
		return
	}
	if by, ok := c.r.Generator(spec.Path.Pos()); path == protobuf && ok && by == "by protoc-gen-go." {
		return
	}
	c.report(text, spec.Path, path, path, nil)
}

func (c *checker) report(text string, at ast.Node, what, path string, fn types.Object) {
	std, known := stdlib[what]
	if !known && !strings.Contains(path, ".") {
		return
	}
	if known && version.Compare(check.StdlibVersion(c.pass, at.Pos()), std.since) == -1 {
		return
	}
	if fn != nil {
		if _, ok := c.facts.Object(fn); ok {
			return
		}
	}
	since := "Go " + strings.TrimPrefix(std.since, "go")
	switch {
	case !known:
		c.r.Report(at, fmt.Sprintf("%s is deprecated: %s", what, text))
	case std.alternative == never:
		c.r.Report(at, fmt.Sprintf("%s has been deprecated since %s because it shouldn't be used: %s", what, since, text))
	case std.alternative == std.since || std.alternative == noLonger:
		c.r.Report(at, fmt.Sprintf("%s has been deprecated since %s: %s", what, since, text))
	default:
		c.r.Report(at, fmt.Sprintf("%s has been deprecated since %s and an alternative has been available since %s: %s",
			what, since, "Go "+strings.TrimPrefix(std.alternative, "go"), text))
	}
}
