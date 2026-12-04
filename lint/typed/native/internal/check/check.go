// Package check holds what the ported staticcheck checks share: how upstream names a callee, decides that a package
// can match at all, filters generated files and renders a node into a message.
package check

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/format"
	"go/token"
	"go/types"
	"go/version"
	"path/filepath"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
)

// Rejects reports whether a cheap test made before the type queries may drop a candidate. The exhaustive build tag
// makes it always false, so the tests under that tag prove that no such test hides a finding.
func Rejects(cheap bool) bool { return cheap && !exhaustive }

// Pick returns the few candidates an index selected, or all of them under the exhaustive build tag.
func Pick[T any](few, all []T) []T {
	if exhaustive {
		return all
	}
	return few
}

// Func returns the function or method an expression names the way upstream's Symbol pattern resolves it: an identifier
// or a selector, instantiated or not, with parentheses ignored; nil for anything else.
func Func(info *types.Info, e ast.Expr) *types.Func {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.IndexExpr:
		e = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		e = ast.Unparen(x.X)
	}
	switch x := e.(type) {
	case *ast.Ident:
		fn, _ := info.ObjectOf(x).(*types.Func)
		return fn
	case *ast.SelectorExpr:
		fn, _ := info.ObjectOf(x.Sel).(*types.Func)
		return fn
	}
	return nil
}

// Name returns the identifier a callee expression ends in, the cheap test to run before asking the type checker for
// its object; it is empty when Func would return nil.
func Name(e ast.Expr) string {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.IndexExpr:
		e = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		e = ast.Unparen(x.X)
	}
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return x.Sel.Name
	}
	return ""
}

// Symbols is a set of functions and methods under the names upstream's Symbol pattern gives them: "fmt.Print",
// "(*log.Logger).Print", "(testing.TB).Error".
type Symbols struct {
	list                func() []string
	once                sync.Once
	names, idents, pkgs map[string]bool
}

// NewSymbols returns the set of the named functions and methods.
func NewSymbols(names ...string) *Symbols { return SymbolsOf(func() []string { return names }) }

// SymbolsOf returns the set of the functions and methods list names, indexed on first use.
func SymbolsOf(list func() []string) *Symbols { return &Symbols{list: list} }

func (s *Symbols) index() {
	s.once.Do(s.build)
}

func (s *Symbols) build() {
	s.names, s.idents, s.pkgs = map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, name := range s.list() {
		owner := name[:strings.LastIndex(name, ".")]
		if recv, ok := strings.CutPrefix(owner, "("); ok {
			recv = strings.TrimPrefix(strings.TrimSuffix(recv, ")"), "*")
			owner = recv[:strings.LastIndex(recv, ".")]
		}
		s.names[name], s.idents[name[strings.LastIndex(name, ".")+1:]], s.pkgs[owner] = true, true, true
	}
}

// Of returns the name of the function of the set that an expression names, or "". It asks the type checker only when
// the expression ends in an identifier of the set, and builds the qualified name only for a function of its packages.
func (s *Symbols) Of(info *types.Info, e ast.Expr) string {
	s.index()
	if Rejects(!s.idents[Name(e)]) {
		return ""
	}
	fn := Func(info, e)
	if fn == nil || Rejects(fn.Pkg() == nil || !s.pkgs[fn.Pkg().Path()]) {
		return ""
	}
	if name := fn.FullName(); s.names[name] {
		return name
	}
	return ""
}

// Calls returns the call an expression is once its parentheses are removed, when its callee is in the set.
func (s *Symbols) Calls(info *types.Info, e ast.Expr) *ast.CallExpr {
	if call, ok := ast.Unparen(e).(*ast.CallExpr); ok && s.Of(info, call.Fun) != "" {
		return call
	}
	return nil
}

// TypeNamed reports whether upstream takes a type for the named one ("context.Context", "net/url.URL"): a basic or
// named type of that name, or an alias of one.
func TypeNamed(t types.Type, name string) bool {
	switch t := t.(type) {
	case *types.Basic:
		return t.Name() == name
	case *types.Named:
		return objectNamed(t.Obj(), name)
	case *types.Alias:
		return objectNamed(t.Obj(), name) || TypeNamed(types.Unalias(t), name)
	}
	return false
}

func objectNamed(obj *types.TypeName, name string) bool {
	path := ""
	if i := strings.LastIndex(name, "."); i >= 0 {
		path, name = name[:i], name[i+1:]
	}
	if obj.Name() == name && (path == "" && obj.Pkg() == nil || obj.Pkg() != nil && obj.Pkg().Path() == path) {
		return true
	}
	if !obj.IsAlias() {
		return false
	}
	if t, ok := types.Unalias(obj.Type()).(interface{ Obj() *types.TypeName }); ok {
		return objectNamed(t.Obj(), name)
	}
	return false
}

// IntegerLiteral returns the constant value of an integer literal as upstream's pattern defines one: an INT literal
// under any number of + and - signs and parentheses.
func IntegerLiteral(info *types.Info, e ast.Expr) (constant.Value, bool) {
	e = ast.Unparen(e)
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind != token.INT {
			return nil, false
		}
	case *ast.UnaryExpr:
		if x.Op != token.ADD && x.Op != token.SUB {
			return nil, false
		}
		if _, ok := IntegerLiteral(info, x.X); !ok {
			return nil, false
		}
	default:
		return nil, false
	}
	tv, ok := info.Types[e]
	return tv.Value, ok && tv.Value != nil
}

// SelectorName returns the name upstream gives what a selector denotes: "path.Name" for a qualified identifier,
// "(recv).Name" for a field or method; it panics on a selector upstream does not support.
func SelectorName(info *types.Info, sel *ast.SelectorExpr) string {
	s := info.Selections[sel]
	if s == nil {
		switch x := sel.X.(type) {
		case *ast.Ident:
			if pkg, ok := info.ObjectOf(x).(*types.PkgName); ok {
				return fmt.Sprintf("%s.%s", pkg.Imported().Path(), sel.Sel.Name)
			}
			return fmt.Sprintf("(%s).%s", info.TypeOf(x), sel.Sel.Name)
		case *ast.SelectorExpr:
			return fmt.Sprintf("(%s).%s", SelectorName(info, x), sel.Sel.Name)
		case *ast.IndexExpr, *ast.IndexListExpr:
			return fmt.Sprintf("(%s).%s", info.TypeOf(x), sel.Sel.Name)
		}
		panic(fmt.Sprintf("unsupported selector: %v", sel))
	}
	t := s.Recv()
	if v, ok := s.Obj().(*types.Var); ok && v.IsField() {
		for p, ok := t.Underlying().(*types.Pointer); ok; p, ok = t.Underlying().(*types.Pointer) {
			t = p.Elem()
		}
	}
	return fmt.Sprintf("(%s).%s", t, s.Obj().Name())
}

// Imports reports whether the package under analysis imports path in one of its files.
func Imports(pkg *types.Package, path string) bool {
	for _, p := range pkg.Imports() {
		if p.Path() == path {
			return true
		}
	}
	return false
}

// Visible reports whether upstream's type index knows a package of that path: one other than the package under
// analysis that a file imports or that owns a field or method used here.
func Visible(pass *analysis.Pass, path string) bool {
	if Imports(pass.Pkg, path) {
		return true
	}
	for _, obj := range pass.TypesInfo.Uses {
		p := obj.Pkg()
		if p != nil && p != pass.Pkg && p.Path() == path && obj.Parent() != p.Scope() {
			return true
		}
	}
	return false
}

// Render prints a node as gofmt would, the text upstream puts into its messages and fixes.
func Render(fset *token.FileSet, n any) string {
	var b bytes.Buffer
	if err := format.Node(&b, fset, n); err != nil {
		panic(err)
	}
	return b.String()
}

// File returns the file of the pass that holds pos, or nil.
func File(pass *analysis.Pass, pos token.Pos) *ast.File {
	tf := pass.Fset.File(pos)
	for _, f := range pass.Files {
		if pass.Fset.File(f.Pos()) == tf {
			return f
		}
	}
	return nil
}

// StdlibVersion returns the Go version whose standard library the file at pos can count on, as upstream decides it:
// the module's, or the file's own when that is newer or the module predates go1.21.
func StdlibVersion(pass *analysis.Pass, pos token.Pos) string {
	module := pass.Pkg.GoVersion()
	f := File(pass, pos)
	if f == nil {
		panic(fmt.Sprintf("no file found for node with position %s", pass.Fset.PositionFor(pos, false)))
	}
	if f.GoVersion != "" && (version.Compare(module, "go1.21") == -1 || version.Compare(f.GoVersion, module) == 1) {
		return f.GoVersion
	}
	return module
}

type origin struct {
	by        string
	generated bool
}

// Reporter reports the diagnostics of one pass and remembers which of its files are generated.
type Reporter struct {
	pass    *analysis.Pass
	origins map[string]origin
}

// NewReporter returns the reporter of a pass.
func NewReporter(pass *analysis.Pass) *Reporter {
	return &Reporter{pass: pass, origins: map[string]origin{}}
}

// Report reports message over the range of n, with its fixes.
func (r *Reporter) Report(n ast.Node, message string, fixes ...analysis.SuggestedFix) {
	r.pass.Report(analysis.Diagnostic{Pos: n.Pos(), End: n.End(), Message: message, SuggestedFixes: fixes})
}

// ReportHandwritten is Report for the checks upstream silences in generated files.
func (r *Reporter) ReportHandwritten(n ast.Node, message string, fixes ...analysis.SuggestedFix) {
	if !r.Generated(n.Pos()) {
		r.Report(n, message, fixes...)
	}
}

// Generated reports whether upstream treats the file a position displays in as generated: a file of the pass with a
// "// Code generated ... DO NOT EDIT." line anywhere in it.
func (r *Reporter) Generated(pos token.Pos) bool {
	return r.origin(displayed(r.pass.Fset, pos)).generated
}

// Generator returns what the file that holds pos says generated it, the text between "// Code generated " and
// " DO NOT EDIT." of its first such line, and whether it is generated at all.
func (r *Reporter) Generator(pos token.Pos) (string, bool) {
	o := r.origin(r.pass.Fset.PositionFor(pos, false).Filename)
	return o.by, o.generated
}

func (r *Reporter) origin(name string) origin {
	known, ok := r.origins[name]
	if ok {
		return known
	}
	for _, f := range r.pass.Files {
		if r.pass.Fset.File(f.Pos()).Name() == name {
			known = generated(r.pass, name)
			break
		}
	}
	r.origins[name] = known
	return known
}

func displayed(fset *token.FileSet, pos token.Pos) string {
	if adjusted := fset.PositionFor(pos, true).Filename; filepath.Ext(adjusted) == ".go" {
		return adjusted
	}
	return fset.PositionFor(pos, false).Filename
}

var (
	generatedPrefix = []byte("// Code generated ")
	generatedSuffix = []byte(" DO NOT EDIT.")
	generatedByCgo  = []byte("// Created by cgo - DO NOT EDIT")
)

func generated(pass *analysis.Pass, path string) origin {
	src, err := pass.ReadFile(path)
	if err != nil {
		return origin{}
	}
	for len(src) > 0 {
		line, rest, terminated := bytes.Cut(src, []byte("\n"))
		if terminated {
			line = bytes.TrimSuffix(line, []byte("\r"))
		}
		if bytes.HasPrefix(line, generatedPrefix) && bytes.HasSuffix(line, generatedSuffix) {
			by := bytes.TrimPrefix(bytes.TrimSuffix(line, generatedSuffix), generatedPrefix)
			if len(line) < len(generatedPrefix)+len(generatedSuffix) {
				by = nil
			}
			return origin{string(by), true}
		}
		if bytes.Equal(line, generatedByCgo) {
			return origin{"by cmd/cgo;", true}
		}
		src = rest
	}
	return origin{}
}

// Terms returns the underlying types of the terms of a type's type set as upstream's typeutil.NewTypeSet lists them:
// the type itself for an ordinary type, nothing for an invalid or unconstrained one.
func Terms(t types.Type) []types.Type {
	if _, param := t.(*types.TypeParam); !param {
		switch u := t.Underlying().(type) {
		case *types.Interface, *types.Union:
		default:
			if u == types.Typ[types.Invalid] {
				return nil
			}
			return []types.Type{u}
		}
	}
	terms := typeutil.NewTypeSet(t).Terms
	out := make([]types.Type, len(terms))
	for i, term := range terms {
		out[i] = term.Type().Underlying()
	}
	return out
}

// LanguageVersion returns the Go version of the file that holds pos, as the type checker recorded it; it may be "".
func LanguageVersion(pass *analysis.Pass, pos token.Pos) string {
	return pass.TypesInfo.FileVersions[File(pass, pos)]
}

// StringConvertibleBytes reports whether an expression is a slice that converts to a string as a slice of bytes, as
// upstream's code.IsOfStringConvertibleByteSlice decides it: from go1.18 on, a slice of a defined byte type counts.
func StringConvertibleBytes(pass *analysis.Pass, e ast.Expr) bool {
	s, ok := pass.TypesInfo.TypeOf(e).Underlying().(*types.Slice)
	if !ok {
		return false
	}
	elem := types.Unalias(s.Elem())
	if version.Compare(LanguageVersion(pass, e.Pos()), "go1.18") >= 0 {
		elem = elem.Underlying()
	}
	return types.Identical(elem, types.Typ[types.Byte])
}

// InTest reports whether pos is in a file whose name ends in _test.go, upstream's code.IsInTest.
func InTest(pass *analysis.Pass, pos token.Pos) bool {
	f := pass.Fset.File(pos)
	return f != nil && strings.HasSuffix(f.Name(), "_test.go")
}
