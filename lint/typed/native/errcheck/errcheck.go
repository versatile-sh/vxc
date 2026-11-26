// Package errcheck is the errcheck linter of github.com/kisielk/errcheck, owned by vxc: calls whose error result is
// dropped, with golangci-lint's errcheck settings and wording.
package errcheck

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typedapi"
)

// DefaultExcludedSymbols are the symbols errcheck v1.30.0 leaves unchecked unless disable-default-exclusions is set. A
// test keeps the list equal to the upstream one.
var DefaultExcludedSymbols = []string{
	"(*bytes.Buffer).Write",
	"(*bytes.Buffer).WriteByte",
	"(*bytes.Buffer).WriteRune",
	"(*bytes.Buffer).WriteString",
	"crypto/rand.Read",
	"errors.AsType",
	"fmt.Print",
	"fmt.Printf",
	"fmt.Println",
	"fmt.Fprint(*bytes.Buffer)",
	"fmt.Fprintf(*bytes.Buffer)",
	"fmt.Fprintln(*bytes.Buffer)",
	"fmt.Fprint(*strings.Builder)",
	"fmt.Fprintf(*strings.Builder)",
	"fmt.Fprintln(*strings.Builder)",
	"fmt.Fprint(os.Stderr)",
	"fmt.Fprintf(os.Stderr)",
	"fmt.Fprintln(os.Stderr)",
	"(*io.PipeReader).CloseWithError",
	"(*io.PipeWriter).CloseWithError",
	"math/rand.Read",
	"(*math/rand.Rand).Read",
	"(*strings.Builder).Write",
	"(*strings.Builder).WriteByte",
	"(*strings.Builder).WriteRune",
	"(*strings.Builder).WriteString",
	"(hash.Hash).Write",
	"(*crypto/sha3.SHA3).Write",
	"(*crypto/sha3.SHAKE).Read",
	"(*crypto/sha3.SHAKE).Write",
	"(*hash/maphash.Hash).Write",
	"(*hash/maphash.Hash).WriteByte",
	"(*hash/maphash.Hash).WriteString",
}

// Analyzer reports what the hosted errcheck reports with golangci-lint's default settings.
var Analyzer = New(typedapi.ErrcheckSettings{})

// New returns the analyzer for the given settings, with an index of the function names the excluded symbols mention.
// A callee outside the index cannot match one, so no qualified name is built for it.
func New(s typedapi.ErrcheckSettings) *analysis.Analyzer {
	var symbols []string
	if !s.DisableDefaultExclusions {
		symbols = append(symbols, DefaultExcludedSymbols...)
	}
	symbols = append(symbols, s.ExcludeFunctions...)
	cfg := config{
		blank:   s.CheckBlank,
		asserts: s.CheckTypeAssertions,
		verbose: s.Verbose,
		exclude: make(map[string]bool, len(symbols)),
		names:   map[string]bool{},
	}
	for _, sym := range symbols {
		cfg.exclude[sym] = true
		for rest := sym; ; {
			_, after, ok := strings.Cut(rest, ".")
			if !ok {
				break
			}
			end := 0
			for end < len(after) && isNameByte(after[end]) {
				end++
			}
			cfg.names[after[:end]] = true
			rest = after
		}
	}
	return &analysis.Analyzer{
		Name:       "errcheck",
		Doc:        "reports calls whose error result is dropped, with golangci-lint's errcheck settings and wording",
		ResultType: reflect.TypeFor[struct{}](),
		Run: func(pass *analysis.Pass) (any, error) {
			v := &visitor{config: &cfg, pass: pass, info: pass.TypesInfo, isError: map[types.Type]bool{}}
			for _, f := range pass.Files {
				ast.Walk(v, f)
			}
			return struct{}{}, nil
		},
	}
}

// Configure builds the analyzer from a linters.settings.errcheck entry.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := typedapi.DecodeSettings[typedapi.ErrcheckSettings]("errcheck", m)
	if err != nil {
		return nil, err
	}
	return New(s), nil
}

func isNameByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

type config struct {
	blank, asserts, verbose bool
	exclude                 map[string]bool
	names                   map[string]bool
}

var errorType = types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

type visitor struct {
	*config
	pass    *analysis.Pass
	info    *types.Info
	isError map[types.Type]bool
}

func (v *visitor) Visit(node ast.Node) ast.Visitor {
	switch stmt := node.(type) {
	case *ast.ExprStmt:
		if call, ok := stmt.X.(*ast.CallExpr); ok {
			if v.callReturnsError(call) && !v.ignoreCall(call) {
				v.report(call.Lparen, call)
			}
		} else if unary := unwrapUnary(stmt.X); unary != nil && unary.Op == token.ARROW {
			if v.receiveReturnsError(unary) {
				v.report(unary.OpPos, nil)
			}
		}
	case *ast.GoStmt:
		if v.callReturnsError(stmt.Call) && !v.ignoreCall(stmt.Call) {
			v.report(stmt.Call.Lparen, stmt.Call)
		}
	case *ast.DeferStmt:
		if v.callReturnsError(stmt.Call) && !v.ignoreCall(stmt.Call) {
			v.report(stmt.Call.Lparen, stmt.Call)
		}
	case *ast.GenDecl:
		if stmt.Tok != token.VAR {
			break
		}
		for _, spec := range stmt.Specs {
			vspec := spec.(*ast.ValueSpec)
			if len(vspec.Values) == 0 {
				continue
			}
			lhs := make([]ast.Expr, len(vspec.Names))
			for i, name := range vspec.Names {
				lhs[i] = name
			}
			if !v.checkAssignment(lhs, vspec.Values) {
				return nil
			}
		}
	case *ast.AssignStmt:
		if !v.checkAssignment(stmt.Lhs, stmt.Rhs) {
			return nil
		}
	case *ast.TypeAssertExpr:
		v.checkAssertExpr(stmt)
		return nil
	case *ast.RangeStmt:
		v.checkRangeStmt(stmt)
	}
	return v
}

func (v *visitor) report(pos token.Pos, call *ast.CallExpr) {
	msg := "Error return value is not checked"
	if call != nil {
		if sel, fn, ok := v.selectorAndFunc(call); ok {
			name := fn.FullName()
			code := cmp.Or(selectorName(sel), name)
			if v.verbose {
				code = name
			}
			msg = fmt.Sprintf("Error return value of %#q is not checked", code)
		}
	}
	v.pass.Report(analysis.Diagnostic{Pos: pos, Message: msg})
}

func (v *visitor) selectorAndFunc(call *ast.CallExpr) (*ast.SelectorExpr, *types.Func, bool) {
	sel, ok := baseCallExpr(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil, nil, false
	}
	fn, ok := v.info.ObjectOf(sel.Sel).(*types.Func)
	if !ok {
		return nil, nil, false
	}
	return sel, fn, true
}

func selectorName(sel *ast.SelectorExpr) string {
	if ident, ok := sel.X.(*ast.Ident); ok {
		return ident.Name + "." + sel.Sel.Name
	}
	if s, ok := sel.X.(*ast.SelectorExpr); ok {
		return selectorName(s) + "." + sel.Sel.Name
	}
	return ""
}

func (v *visitor) namesForExcludeCheck(call *ast.CallExpr) []string {
	sel, fn, ok := v.selectorAndFunc(call)
	if !ok || !v.names[fn.Name()] {
		return nil
	}
	name := fn.FullName()
	selection, ok := v.info.Selections[sel]
	if !ok {
		return []string{name}
	}
	ts, ok := walkThroughEmbeddedInterfaces(selection)
	if !ok {
		return []string{name}
	}
	result := make([]string, len(ts))
	for i, t := range ts {
		result[i] = fmt.Sprintf("(%s).%s", t.String(), fn.Name())
	}
	return result
}

func (v *visitor) argName(expr ast.Expr) string {
	if sel, ok := expr.(*ast.SelectorExpr); ok {
		if obj := v.info.ObjectOf(sel.Sel); obj != nil {
			vr, ok := obj.(*types.Var)
			if ok && vr.Pkg() != nil && vr.Pkg().Name() == "os" && (vr.Name() == "Stderr" || vr.Name() == "Stdout") {
				return "os." + vr.Name()
			}
		}
	}
	t := v.info.TypeOf(expr)
	if t == nil {
		return ""
	}
	return t.String()
}

func (v *visitor) excludeCall(call *ast.CallExpr) bool {
	names := v.namesForExcludeCheck(call)
	if len(names) == 0 {
		return false
	}
	var arg0 string
	if len(call.Args) > 0 {
		arg0 = v.argName(call.Args[0])
	}
	for _, name := range names {
		if v.exclude[name] {
			return true
		}
		if arg0 != "" && v.exclude[name+"("+arg0+")"] {
			return true
		}
	}
	return false
}

func (v *visitor) ignoreCall(call *ast.CallExpr) bool {
	return v.excludeCall(call) || v.isErrorsAsType(call)
}

func baseCallExpr(fun ast.Expr) ast.Expr {
	for {
		switch f := fun.(type) {
		case *ast.IndexExpr:
			fun = f.X
		case *ast.IndexListExpr:
			fun = f.X
		case *ast.ParenExpr:
			fun = f.X
		default:
			return fun
		}
	}
}

func (v *visitor) isErrorsAsType(call *ast.CallExpr) bool {
	if call == nil || call.Fun == nil {
		return false
	}
	sel, ok := baseCallExpr(call.Fun).(*ast.SelectorExpr)
	if !ok || sel == nil || sel.Sel == nil {
		return false
	}
	if sel.Sel.Name != "AsType" {
		return false
	}
	pkgIdent, ok := sel.X.(*ast.Ident)
	if !ok || pkgIdent == nil {
		return false
	}
	if fn, ok := v.info.ObjectOf(sel.Sel).(*types.Func); ok {
		if fn.Pkg() != nil && nonVendoredPkgPath(fn.Pkg().Path()) == "errors" && fn.Name() == "AsType" {
			return true
		}
	}
	if pkgName, ok := v.info.Uses[pkgIdent].(*types.PkgName); ok {
		if pkgName.Imported() != nil && nonVendoredPkgPath(pkgName.Imported().Path()) == "errors" {
			return true
		}
	}
	return pkgIdent.Name == "errors"
}

func nonVendoredPkgPath(pkgPath string) string {
	i := strings.LastIndex(pkgPath, "/vendor/")
	if i == -1 {
		return pkgPath
	}
	return pkgPath[i+len("/vendor/"):]
}

func (v *visitor) errorsByArg(call *ast.CallExpr) []bool {
	if v.info.Types[call.Fun].IsType() {
		return []bool{false}
	}
	switch t := v.info.Types[call].Type.(type) {
	case *types.Named:
		return []bool{v.isErrorType(t)}
	case *types.Pointer:
		return []bool{v.isErrorType(t)}
	case *types.Tuple:
		s := make([]bool, t.Len())
		for i := range s {
			switch et := t.At(i).Type().(type) {
			case *types.Named:
				s[i] = v.isErrorType(et)
			case *types.Pointer:
				s[i] = v.isErrorType(et)
			}
		}
		return s
	}
	return []bool{false}
}

func (v *visitor) callReturnsError(call *ast.CallExpr) bool {
	if v.isRecover(call) {
		return true
	}
	for _, isError := range v.errorsByArg(call) {
		if isError {
			return true
		}
	}
	return false
}

func (v *visitor) isRecover(call *ast.CallExpr) bool {
	if fun, ok := call.Fun.(*ast.Ident); ok {
		if _, ok := v.info.Uses[fun].(*types.Builtin); ok {
			return fun.Name == "recover"
		}
	}
	return false
}

func (v *visitor) isErrorType(t types.Type) bool {
	if t == nil {
		return false
	}
	if r, ok := v.isError[t]; ok {
		return r
	}
	r := types.Implements(types.Unalias(t), errorType)
	v.isError[t] = r
	return r
}

func (v *visitor) checkAssignment(lhs, rhs []ast.Expr) (followed bool) {
	if len(rhs) == 1 {
		switch r := rhs[0].(type) {
		case *ast.CallExpr:
			if !v.blank || !hasBlank(lhs) || v.ignoreCall(r) {
				return true
			}
			isError := v.errorsByArg(r)
			for i, e := range lhs {
				if id, ok := e.(*ast.Ident); ok {
					if id.Name == "_" && (v.isRecover(r) || (i < len(isError) && isError[i])) {
						v.report(id.NamePos, r)
					}
				}
			}
			return true
		case *ast.TypeAssertExpr:
			if !v.asserts {
				return false
			}
			if r.Type == nil {
				return false
			}
			if len(lhs) < 2 {
				v.report(r.Pos(), nil)
			} else if id, ok := lhs[1].(*ast.Ident); ok && v.blank && id.Name == "_" {
				v.report(id.NamePos, nil)
			}
			return false
		}
		if unary := unwrapUnary(rhs[0]); unary != nil && unary.Op == token.ARROW {
			if !v.blank {
				return true
			}
			if len(lhs) >= 1 && v.receiveReturnsError(unary) {
				if id, ok := lhs[0].(*ast.Ident); ok && id.Name == "_" {
					v.report(id.NamePos, nil)
				}
			}
		}
		return true
	}
	for i, e := range lhs {
		id, ok := e.(*ast.Ident)
		if !ok || i >= len(rhs) {
			continue
		}
		switch r := rhs[i].(type) {
		case *ast.CallExpr:
			if v.blank && id.Name == "_" && !v.ignoreCall(r) && v.callReturnsError(r) {
				v.report(id.NamePos, r)
			}
		case *ast.TypeAssertExpr:
			if v.asserts && r.Type != nil {
				v.report(id.NamePos, nil)
			}
		default:
			if unary := unwrapUnary(rhs[i]); unary != nil && unary.Op == token.ARROW {
				if v.blank && id.Name == "_" && v.receiveReturnsError(unary) {
					v.report(id.NamePos, nil)
				}
			}
		}
	}
	return true
}

func hasBlank(lhs []ast.Expr) bool {
	for _, e := range lhs {
		if id, ok := e.(*ast.Ident); ok && id.Name == "_" {
			return true
		}
	}
	return false
}

func (v *visitor) checkAssertExpr(expr *ast.TypeAssertExpr) {
	if v.asserts && expr.Type != nil {
		v.report(expr.Pos(), nil)
	}
}

func unwrapCall(expr ast.Expr) *ast.CallExpr {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		default:
			call, _ := expr.(*ast.CallExpr)
			return call
		}
	}
}

func unwrapUnary(expr ast.Expr) *ast.UnaryExpr {
	for {
		switch e := expr.(type) {
		case *ast.ParenExpr:
			expr = e.X
		default:
			unary, _ := expr.(*ast.UnaryExpr)
			return unary
		}
	}
}

func unwrapExpr(expr ast.Expr) ast.Expr {
	for {
		e, ok := expr.(*ast.ParenExpr)
		if !ok {
			return expr
		}
		expr = e.X
	}
}

func (v *visitor) receiveReturnsError(unary *ast.UnaryExpr) bool {
	if unary.Op != token.ARROW {
		return false
	}
	t := v.info.TypeOf(unwrapExpr(unary.X))
	if t == nil {
		t = v.info.TypeOf(unary.X)
		if t == nil {
			return false
		}
	}
	ch, ok := types.Unalias(t).Underlying().(*types.Chan)
	if !ok {
		return false
	}
	return v.isErrorType(ch.Elem())
}

func (v *visitor) checkRangeStmt(stmt *ast.RangeStmt) {
	t := v.info.TypeOf(stmt.X)
	if t == nil {
		return
	}
	sig, ok := types.Unalias(t).Underlying().(*types.Signature)
	if !ok {
		return
	}
	if sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return
	}
	yieldSig, ok := types.Unalias(sig.Params().At(0).Type()).Underlying().(*types.Signature)
	if !ok {
		return
	}
	if yieldSig.Results().Len() != 1 {
		return
	}
	resBasic, ok := yieldSig.Results().At(0).Type().Underlying().(*types.Basic)
	if !ok || resBasic.Info()&types.IsBoolean == 0 {
		return
	}
	call := unwrapCall(stmt.X)
	if call != nil && v.ignoreCall(call) {
		return
	}
	numYieldParams := yieldSig.Params().Len()
	if numYieldParams == 0 || numYieldParams > 2 {
		return
	}
	for i := range numYieldParams {
		if !v.isErrorType(yieldSig.Params().At(i).Type()) {
			continue
		}
		var expr ast.Expr
		if i == 0 {
			expr = stmt.Key
		} else {
			expr = stmt.Value
		}
		if expr == nil {
			v.report(stmt.Pos(), call)
			break
		} else if id, ok := expr.(*ast.Ident); ok && id.Name == "_" {
			if v.blank {
				v.report(id.NamePos, call)
			}
		}
	}
}
