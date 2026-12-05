// Package wrapcheck is the wrapcheck linter of github.com/tomarrell/wrapcheck/v2, owned by vxc: errors returned from
// other packages or interfaces must be wrapped, with golangci-lint's wrapcheck settings.
package wrapcheck

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"regexp"
	"strings"

	"github.com/gobwas/glob"
	"golang.org/x/tools/go/analysis"
)

var errorType = types.Universe.Lookup("error").Type()

// DefaultIgnoreSigs are the signatures whose errors golangci-lint accepts unwrapped unless ignoreSigs replaces them.
var DefaultIgnoreSigs = []string{
	".Errorf(",
	"errors.New(",
	"errors.Unwrap(",
	"errors.Join(",
	".Wrap(",
	".Wrapf(",
	".WithMessage(",
	".WithMessagef(",
	".WithStack(",
}

// WrapcheckConfig holds the settings of the wrapcheck analyzer, named as golangci-lint names them.
type WrapcheckConfig struct {
	IgnoreSigs []string `mapstructure:"ignoreSigs" yaml:"ignoreSigs"`

	ExtraIgnoreSigs []string `mapstructure:"extraIgnoreSigs" yaml:"extraIgnoreSigs"`

	IgnoreSigRegexps []string `mapstructure:"ignoreSigRegexps" yaml:"ignoreSigRegexps"`

	IgnorePackageGlobs []string `mapstructure:"ignorePackageGlobs" yaml:"ignorePackageGlobs"`

	IgnoreInterfaceRegexps []string `mapstructure:"ignoreInterfaceRegexps" yaml:"ignoreInterfaceRegexps"`

	ReportInternalErrors bool `mapstructure:"reportInternalErrors" yaml:"reportInternalErrors"`
}

// NewDefaultConfig returns the configuration golangci-lint uses when no wrapcheck setting is given.
func NewDefaultConfig() WrapcheckConfig {
	return WrapcheckConfig{
		IgnoreSigs:             DefaultIgnoreSigs,
		IgnoreSigRegexps:       []string{},
		IgnorePackageGlobs:     []string{},
		IgnoreInterfaceRegexps: []string{},
	}
}

// NewAnalyzer returns the wrapcheck analyzer for cfg.
func NewAnalyzer(cfg WrapcheckConfig) *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "wrapcheck",
		Doc:  "Checks that errors returned from external packages are wrapped",
		Run:  run(cfg),
	}
}

func run(cfg WrapcheckConfig) func(*analysis.Pass) (interface{}, error) {
	var (
		c   = checker{cfg: cfg}
		err error
	)

	c.sig, err = compileRegexps(cfg.IgnoreSigRegexps)
	if err == nil {
		c.inter, err = compileRegexps(cfg.IgnoreInterfaceRegexps)
	}
	if err == nil {
		c.pkgs, err = compileGlobs(cfg.IgnorePackageGlobs)
	}

	return func(pass *analysis.Pass) (interface{}, error) {
		if err != nil {
			return nil, err
		}

		for _, file := range pass.Files {
			var parents []ast.Node

			ast.Inspect(file, func(n ast.Node) bool {
				if n == nil {
					parents = parents[:len(parents)-1]
				} else {
					parents = append(parents, n)
				}

				if ret, ok := n.(*ast.ReturnStmt); ok && len(ret.Results) > 0 {
					c.returnStmt(pass, file, parents, ret)
				}

				return true
			})
		}

		return nil, nil
	}
}

type checker struct {
	cfg   WrapcheckConfig
	sig   []*regexp.Regexp
	inter []*regexp.Regexp
	pkgs  []globMatcher
}

func (c checker) returnStmt(pass *analysis.Pass, file *ast.File, parents []ast.Node, ret *ast.ReturnStmt) {
	for idx, expr := range ret.Results {
		if c.result(pass, file, parents, expr, idx) {
			return
		}
	}
}

func (c checker) result(pass *analysis.Pass, file *ast.File, parents []ast.Node, expr ast.Expr, idx int) (stop bool) {
	if call, ok := expr.(*ast.CallExpr); ok {
		if enclosedByFuncLit(parents) {
			return true
		}
		if isError(pass.TypesInfo.TypeOf(expr)) && isWrappableResult(pass, parents, idx) {
			c.report(pass, call, expr.Pos())
			return true
		}
		tup, ok := pass.TypesInfo.TypeOf(expr).(*types.Tuple)
		if !ok {
			return true
		}
		for i := 0; i < tup.Len(); i++ {
			v := tup.At(i)
			if v == nil {
				return true
			}
			if isError(v.Type()) && isWrappableResult(pass, parents, i) {
				c.report(pass, call, expr.Pos())
				return true
			}
		}
	}

	if !isError(pass.TypesInfo.TypeOf(expr)) || !isWrappableResult(pass, parents, idx) {
		return false
	}

	ident, ok := expr.(*ast.Ident)
	if !ok {
		return true
	}
	call, ok := identCall(pass, file, ident)
	if !ok {
		return true
	}
	c.report(pass, call, ident.NamePos)
	return false
}

func (c checker) report(pass *analysis.Pass, call *ast.CallExpr, pos token.Pos) {
	reportUnwrapped(pass, call, pos, c.cfg, c.sig, c.inter, c.pkgs)
}

func enclosedByFuncLit(parents []ast.Node) bool {
	for i := len(parents) - 1; i > 0; i-- {
		switch parents[i].(type) {
		case *ast.FuncLit:
			return true
		case *ast.FuncDecl:
			return false
		}
	}
	return false
}

func identCall(pass *analysis.Pass, file *ast.File, ident *ast.Ident) (*ast.CallExpr, bool) {
	if shortAss := prevErrAssign(pass, file, ident); shortAss != nil {
		call, ok := shortAss.Rhs[0].(*ast.CallExpr)
		return call, ok
	}
	if isUnresolved(file, ident) || ident.Obj == nil {
		return nil, false
	}
	vSpec, ok := ident.Obj.Decl.(*ast.ValueSpec)
	if !ok || len(vSpec.Values) < 1 {
		return nil, false
	}
	call, ok := vSpec.Values[0].(*ast.CallExpr)
	return call, ok
}

func reportUnwrapped(
	pass *analysis.Pass,
	call *ast.CallExpr,
	tokenPos token.Pos,
	cfg WrapcheckConfig,
	regexpsSig []*regexp.Regexp,
	regexpsInter []*regexp.Regexp,
	pkgGlobs []globMatcher,
) {
	if cfg.ReportInternalErrors {
		fnIdent, ok := call.Fun.(*ast.Ident)
		if ok {
			fnSig := objectString(pass.Pkg, pass.Fset, pass.TypesInfo.ObjectOf(fnIdent))

			if checkSignature(cfg, regexpsSig, fnSig) {
				return
			}

			pass.Reportf(tokenPos, "package-internal error should be wrapped: sig: %s", fnSig)
			return
		}
	}

	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return
	}

	fnSig := objectString(pass.Pkg, pass.Fset, pass.TypesInfo.ObjectOf(sel.Sel))

	if checkSignature(cfg, regexpsSig, fnSig) {
		return
	}

	if sel.Sel.IsExported() && isInterface(pass, sel) {
		pkgPath := pass.TypesInfo.ObjectOf(sel.Sel).Pkg().Path()
		name := types.TypeString(pass.TypesInfo.TypeOf(sel.X), func(p *types.Package) string { return p.Name() })
		if !containsMatch(regexpsInter, name) && !containsMatchGlob(pkgGlobs, pkgPath) {
			pass.Reportf(tokenPos, "error returned from interface method should be wrapped: sig: %s", fnSig)
			return
		}
	}

	if isFromOtherPkg(pass, sel, pkgGlobs) {
		pass.Reportf(tokenPos, "error returned from external package is unwrapped: sig: %s", fnSig)
		return
	}

	if cfg.ReportInternalErrors {
		pass.Reportf(tokenPos, "package-internal error should be wrapped: sig: %s", fnSig)
		return
	}
}

func checkSignature(cfg WrapcheckConfig, regexpsSig []*regexp.Regexp, fnSig string) bool {
	return contains(cfg.IgnoreSigs, fnSig) || contains(cfg.ExtraIgnoreSigs, fnSig) || containsMatch(regexpsSig, fnSig)
}

func isInterface(pass *analysis.Pass, sel *ast.SelectorExpr) bool {
	_, ok := pass.TypesInfo.TypeOf(sel.X).Underlying().(*types.Interface)

	return ok
}

func isFromOtherPkg(pass *analysis.Pass, sel *ast.SelectorExpr, pkgGlobs []globMatcher) bool {
	fn := pass.TypesInfo.ObjectOf(sel.Sel)
	if containsMatchGlob(pkgGlobs, fn.Pkg().Path()) {
		return false
	}

	if pass.Pkg.Path() == fn.Pkg().Path() {
		return false
	}

	return true
}

func prevErrAssign(pass *analysis.Pass, file *ast.File, returnIdent *ast.Ident) *ast.AssignStmt {
	var assigns []*ast.AssignStmt

	ast.Inspect(file, func(n ast.Node) bool {
		if ass, ok := n.(*ast.AssignStmt); ok {
			for _, expr := range ass.Lhs {
				if !isError(pass.TypesInfo.TypeOf(expr)) {
					continue
				}

				if assIdent, ok := expr.(*ast.Ident); ok {
					if assIdent.Obj == nil || returnIdent.Obj == nil {
						return true
					} else if assIdent.Obj.Decl == returnIdent.Obj.Decl {
						assigns = append(assigns, ass)
					}
				}
			}
		}

		return true
	})

	var mostRecentAssign *ast.AssignStmt

	for _, ass := range assigns {
		if ass.Pos() > returnIdent.Pos() {
			break
		}

		mostRecentAssign = ass
	}

	return mostRecentAssign
}

func contains(slice []string, el string) bool {
	for _, s := range slice {
		if strings.Contains(el, s) {
			return true
		}
	}

	return false
}

func containsMatch(regexps []*regexp.Regexp, el string) bool {
	for _, re := range regexps {
		if re.MatchString(el) {
			return true
		}
	}

	return false
}

func containsMatchGlob(globs []globMatcher, el string) bool {
	for _, g := range globs {
		if g.Match(el) {
			return true
		}
	}

	return false
}

func isError(typ types.Type) bool {
	if typ == nil {
		return false
	}

	return types.Implements(typ, errorType.Underlying().(*types.Interface))
}

func isWrappableResult(pass *analysis.Pass, parents []ast.Node, idx int) bool {
	for i := len(parents) - 1; i >= 0; i-- {
		var typ types.Type
		switch fn := parents[i].(type) {
		case *ast.FuncLit:
			typ = pass.TypesInfo.TypeOf(fn)
		case *ast.FuncDecl:
			typ = pass.TypesInfo.TypeOf(fn.Name)
		default:
			continue
		}

		sig, ok := typ.(*types.Signature)
		if !ok || idx >= sig.Results().Len() {
			return false
		}

		return types.AssignableTo(errorType, sig.Results().At(idx).Type())
	}

	return false
}

func isUnresolved(file *ast.File, ident *ast.Ident) bool {
	for _, unresolvedIdent := range file.Unresolved {
		if unresolvedIdent.Pos() == ident.Pos() {
			return true
		}
	}

	return false
}

func compileRegexps(regexps []string) ([]*regexp.Regexp, error) {
	compiledRegexps := make([]*regexp.Regexp, len(regexps))
	for idx, reg := range regexps {
		re, err := regexp.Compile(reg)
		if err != nil {
			return nil, fmt.Errorf("unable to compile regexp %s: %w", reg, err)
		}

		compiledRegexps[idx] = re
	}

	return compiledRegexps, nil
}

type globMatcher interface {
	Match(s string) bool
}

func compileGlobs(globs []string) ([]globMatcher, error) {
	compiledGlobs := make([]globMatcher, len(globs))
	for idx, globString := range globs {
		g, err := glob.Compile(globString)
		if err != nil {
			return nil, fmt.Errorf("unable to compile glob %q: %w", globString, err)
		}

		compiledGlobs[idx] = g
	}
	return compiledGlobs, nil
}
