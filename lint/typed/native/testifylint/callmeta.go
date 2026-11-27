package testifylint

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/token"
	"go/types"
	"strings"

	"golang.org/x/tools/go/analysis"
)

const (
	modulePath     = "github.com/stretchr/testify"
	assertPkgName  = "assert"
	requirePkgName = "require"
	assertPkgPath  = modulePath + "/" + assertPkgName
	requirePkgPath = modulePath + "/" + requirePkgName
)

// Checker is a named checker of the testifylint analyzer.
type Checker interface {
	Name() string
}

// RegularChecker checks one assertion call given in CallMeta form.
type RegularChecker interface {
	Checker
	Check(pass *analysis.Pass, call *CallMeta) *analysis.Diagnostic
}

// CallMeta is the meta information of a testify assertion call, such as assert.Equal(t, 42, result, "comment").
type CallMeta struct {
	Range        analysis.Range
	IsAssert     bool
	SelectorXStr string
	Fn           FnMeta
	Args         []ast.Expr
}

// FnMeta is the meta information of the assertion function, such as Equal.
type FnMeta struct {
	Range        analysis.Range
	Name         string
	NameFTrimmed string
	IsFmt        bool
}

func newCallMeta(pass *analysis.Pass, ce *ast.CallExpr) *CallMeta {
	se, ok := ce.Fun.(*ast.SelectorExpr)
	if !ok || se.Sel == nil {
		return nil
	}
	fnName := se.Sel.Name
	initiatorPkg := func() *types.Package {
		if sel, isSel := pass.TypesInfo.Selections[se]; isSel {
			return sel.Obj().Pkg()
		}
		if id, isIdent := se.X.(*ast.Ident); isIdent {
			if pkg, isPkgName := pass.TypesInfo.ObjectOf(id).(*types.PkgName); isPkgName {
				return pkg.Imported()
			}
		}
		return nil
	}()
	if initiatorPkg == nil {
		return nil
	}
	isAssert := isPkg(initiatorPkg, assertPkgName, assertPkgPath)
	isRequire := isPkg(initiatorPkg, requirePkgName, requirePkgPath)
	if !isAssert && !isRequire {
		return nil
	}
	return &CallMeta{
		Range:        ce,
		IsAssert:     isAssert,
		SelectorXStr: nodeString(pass.Fset, se.X),
		Fn: FnMeta{
			Range:        se.Sel,
			Name:         fnName,
			NameFTrimmed: strings.TrimSuffix(fnName, "f"),
			IsFmt:        strings.HasSuffix(fnName, "f"),
		},
		Args: trimTArg(pass, ce.Args),
	}
}

func trimTArg(pass *analysis.Pass, args []ast.Expr) []ast.Expr {
	if len(args) == 0 {
		return args
	}
	if implementsTestingT(pass, args[0]) {
		return args[1:]
	}
	return args
}

func implementsTestingT(pass *analysis.Pass, e ast.Expr) bool {
	return implementsIface(pass, e, assertPkgPath) || implementsIface(pass, e, requirePkgPath)
}

func implementsIface(pass *analysis.Pass, e ast.Expr, pkgPath string) bool {
	obj := objectOf(pass.Pkg, pkgPath, "TestingT")
	if obj == nil {
		return false
	}
	t := pass.TypesInfo.TypeOf(e)
	return t != nil && types.Implements(t, obj.Type().Underlying().(*types.Interface))
}

func isPkg(pkg *types.Package, name, path string) bool {
	return pkg.Name() == name && trimVendor(pkg.Path()) == path
}

func trimVendor(path string) string {
	return strings.TrimPrefix(path, "vendor/")
}

func objectOf(pkg *types.Package, objPkg, objName string) types.Object {
	if pkg.Path() == objPkg {
		return pkg.Scope().Lookup(objName)
	}
	for _, i := range pkg.Imports() {
		if trimVendor(i.Path()) == objPkg {
			return i.Scope().Lookup(objName)
		}
	}
	return nil
}

func nodeString(fset *token.FileSet, node ast.Node) string {
	buf := new(bytes.Buffer)
	if err := format.Node(buf, fset, node); err != nil {
		return ""
	}
	return buf.String()
}
