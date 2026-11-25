// Package slogstyle checks log/slog calls as golangci-lint's sloglint does, written from the black-box SPEC.md.
package slogstyle

import (
	"go/ast"
	"go/token"
	"go/types"
	"go/version"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/rules/slogstyle/options"
)

// Analyzer reports log/slog style issues with golangci-lint's default sloglint settings.
var Analyzer = &analysis.Analyzer{Name: "sloglint", Doc: doc, Run: runDefault}

// Configure builds the analyzer from a linters.settings.sloglint map, decoded as loosely as golangci-lint decodes it.
func Configure(m map[string]any) (*analysis.Analyzer, error) {
	s, err := options.Decode(m)
	if err != nil {
		return nil, err
	}
	return newAnalyzer(s), nil
}

// Imports names the packages a package must be or import to get a finding with these settings: log/slog and the
// package of each custom function; nil, when the settings do not decode, lets every package through.
func Imports(m map[string]any) []string {
	s, err := options.Decode(m)
	if err != nil {
		return nil
	}
	out := []string{slogPath}
	for _, f := range s.CustomFuncs {
		name := strings.TrimPrefix(f.Name, "(")
		if recv, _, ok := strings.Cut(name, ")"); ok {
			name = strings.TrimPrefix(recv, "*")
		}
		if i := strings.LastIndexByte(name, '.'); i > 0 {
			out = append(out, name[:i])
		}
	}
	return out
}

func newAnalyzer(s options.Options) *analysis.Analyzer {
	return &analysis.Analyzer{Name: "sloglint", Doc: doc, Run: func(pass *analysis.Pass) (any, error) { return nil, run(s, pass) }}
}

const doc = "check log/slog calls: argument kinds, the default and global loggers, context methods, message and key style"

func runDefault(pass *analysis.Pass) (any, error) { return nil, run(options.Default, pass) }

const slogPath = "log/slog"

type checker struct {
	options.Options
	pass    *analysis.Pass
	file    *ast.File
	specs   map[token.Pos]*ast.ValueSpec
	stack   []ast.Node
	discard bool
}

func (c *checker) declaredLiteral(obj *types.Const) (string, bool) {
	if obj.Pos() < c.file.Pos() || obj.Pos() >= c.file.End() {
		return "", false
	}
	if c.specs == nil {
		c.specs = map[token.Pos]*ast.ValueSpec{}
		ast.Inspect(c.file, func(n ast.Node) bool {
			if vs, ok := n.(*ast.ValueSpec); ok {
				for _, id := range vs.Names {
					c.specs[id.Pos()] = vs
				}
			}
			return true
		})
	}
	vs := c.specs[obj.Pos()]
	if vs == nil || len(vs.Values) == 0 {
		return "", false
	}
	lit, ok := vs.Values[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(lit.Value)
	return v, err == nil
}

func run(s options.Options, pass *analysis.Pass) error {
	if len(s.CustomFuncs) == 0 && pass.Pkg.Path() != slogPath && !slices.ContainsFunc(pass.Pkg.Imports(), func(p *types.Package) bool { return p.Path() == slogPath }) {
		return nil
	}
	c := &checker{Options: s, pass: pass, discard: pass.Pkg.GoVersion() == "" || version.Compare(pass.Pkg.GoVersion(), "go1.24") >= 0}
	for _, f := range pass.Files {
		c.stack, c.file, c.specs = c.stack[:0], f, nil
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				c.stack = c.stack[:len(c.stack)-1]
				return true
			}
			c.stack = append(c.stack, n)
			switch x := n.(type) {
			case *ast.CallExpr:
				c.call(x)
			case *ast.CompositeLit:
				c.attrLit(x)
			}
			return true
		})
	}
	return nil
}

func isSlogNamed(t types.Type, name string) bool {
	n, ok := types.Unalias(t).(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == slogPath && n.Obj().Name() == name
}

func isNamed(t types.Type, path, name string) bool {
	n, ok := t.(*types.Named)
	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == path && n.Obj().Name() == name
}

func (c *checker) isAttr(e ast.Expr) bool {
	t := c.pass.TypesInfo.TypeOf(e)
	return t != nil && isSlogNamed(t, "Attr")
}

func (c *checker) isKey(e ast.Expr) bool {
	b, ok := types.Unalias(c.pass.TypesInfo.TypeOf(e)).(*types.Basic)
	return ok && (b.Kind() == types.String || b.Kind() == types.UntypedString)
}

type shape struct {
	msgPos, argsPos int
	std             bool
	global          bool
	level           bool
}

func stdShape(fn *types.Func) (shape, bool) {
	sig := fn.Signature()
	if recv := sig.Recv(); recv != nil {
		p, ok := recv.Type().(*types.Pointer)
		if !ok || !isSlogNamed(p.Elem(), "Logger") {
			return shape{}, false
		}
	}
	s := shape{msgPos: -1, argsPos: -1, std: true, global: sig.Recv() == nil}
	switch fn.Name() {
	case "Debug", "Info", "Warn", "Error":
		s.msgPos, s.argsPos, s.level = 0, 1, true
	case "DebugContext", "InfoContext", "WarnContext", "ErrorContext":
		s.msgPos, s.argsPos = 1, 2
	case "Log", "LogAttrs":
		s.msgPos, s.argsPos = 2, 3
	case "With":
		s.argsPos = 0
	case "Group":
		if sig.Recv() != nil {
			return shape{}, false
		}
		s.argsPos, s.global = 1, false
	default:
		return shape{}, false
	}
	return s, true
}

func (c *checker) call(call *ast.CallExpr) {
	fn, _ := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	if fn == nil || fn.Pkg() == nil {
		return
	}
	if fn.Pkg().Path() == slogPath {
		if fn.Signature().Recv() == nil {
			c.slogFunc(fn, call)
		}
		if s, ok := stdShape(fn); ok {
			c.check(fn, call, s)
		}
		return
	}
	if len(c.CustomFuncs) == 0 {
		return
	}
	if recv := fn.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
		return
	}
	name := fn.FullName()
	for _, f := range c.CustomFuncs {
		if f.Name == name {
			c.check(fn, call, shape{msgPos: f.MsgPos, argsPos: f.ArgsPos})
		}
	}
}

func (c *checker) slogFunc(fn *types.Func, call *ast.CallExpr) {
	switch fn.Name() {
	case "NewJSONHandler", "NewTextHandler":
		if c.discard && len(call.Args) > 0 {
			if sel, ok := call.Args[0].(*ast.SelectorExpr); ok {
				if v, ok := c.pass.TypesInfo.Uses[sel.Sel].(*types.Var); ok && v.Pkg() != nil && v.Pkg().Path() == "io" && v.Name() == "Discard" {
					c.pass.Reportf(call.Pos(), "use slog.DiscardHandler instead")
				}
			}
		}
		return
	}
	switch fn.Name() {
	case "Any", "Bool", "Duration", "Float64", "Group", "Int", "Int64", "String", "Time", "Uint64":
		if len(call.Args) > 0 {
			c.key(call.Args[0])
		}
	}
}

func (c *checker) attrLit(lit *ast.CompositeLit) {
	t := c.pass.TypesInfo.TypeOf(lit)
	if t == nil || !isSlogNamed(t, "Attr") {
		return
	}
	for i, e := range lit.Elts {
		kv, ok := e.(*ast.KeyValueExpr)
		switch {
		case !ok && i == 0:
			c.key(e)
		case ok:
			if id, ok := kv.Key.(*ast.Ident); ok && id.Name == "Key" {
				c.key(kv.Value)
			}
		}
	}
}

func (c *checker) check(fn *types.Func, call *ast.CallExpr, s shape) {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok && s.std {
		c.globalLogger(call, sel, s)
		if s.level && (c.Context == "all" || c.Context == "scope" && c.contextInScope()) {
			c.pass.Reportf(sel.Sel.Pos(), "%sContext should be used instead", fn.Name())
		}
	}
	if s.msgPos >= 0 && s.msgPos < len(call.Args) {
		c.message(call.Args[s.msgPos])
	}
	if s.argsPos < 0 || s.argsPos >= len(call.Args) {
		return
	}
	args := call.Args[s.argsPos:]
	if call.Ellipsis.IsValid() {
		args = args[:len(args)-1]
	}
	var keys []ast.Expr
	var attrs, lined []token.Pos
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case c.isGroupCall(a):
			lined = append(lined, a.Pos())
		case c.isAttr(a):
			attrs = append(attrs, a.Pos())
			lined = append(lined, a.Pos())
		case c.isKey(a):
			keys = append(keys, a)
			i++
		}
	}
	if len(attrs) > 0 && len(keys) > 0 && c.NoMixedArgs {
		c.pass.Reportf(attrs[0], "key-value pairs and attributes should not be mixed")
	}
	if len(attrs) > 0 && c.KVOnly {
		c.pass.Reportf(attrs[0], "attributes should not be used")
	}
	if c.ArgsOnSepLines {
		c.separateLines(keys, lined)
	}
	for _, k := range keys {
		c.key(k)
	}
	if len(keys) > 0 && c.AttrOnly {
		c.pass.Reportf(keys[0].Pos(), "key-value pairs should not be used")
	}
}

func (c *checker) separateLines(keys []ast.Expr, lined []token.Pos) {
	prev := -1
	for i, k := range keys {
		line := c.pass.Fset.Position(k.Pos()).Line
		if i > 0 && line == prev {
			c.pass.Reportf(k.Pos(), "arguments should be put on separate lines")
			return
		}
		prev = line
	}
	for _, p := range lined {
		line := c.pass.Fset.Position(p).Line
		if line == prev {
			c.pass.Reportf(p, "arguments should be put on separate lines")
			return
		}
		prev = line
	}
}

func (c *checker) isGroupCall(e ast.Expr) bool {
	call, ok := e.(*ast.CallExpr)
	if !ok {
		return false
	}
	fn, _ := typeutil.Callee(c.pass.TypesInfo, call).(*types.Func)
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == slogPath && fn.Name() == "Group" && fn.Signature().Recv() == nil
}

func (c *checker) globalLogger(call *ast.CallExpr, sel *ast.SelectorExpr, s shape) {
	id, ok := sel.X.(*ast.Ident)
	if c.NoGlobal == "" || !ok {
		return
	}
	switch obj := c.pass.TypesInfo.Uses[id].(type) {
	case *types.PkgName:
		if s.global && id.Name == "slog" {
			c.pass.Reportf(call.Pos(), "default logger should not be used")
		}
	case *types.Var:
		if c.NoGlobal != "all" || obj.Pkg() != c.pass.Pkg || obj.Parent() != c.pass.Pkg.Scope() {
			return
		}
		if p, ok := obj.Type().(*types.Pointer); ok && isSlogNamed(p.Elem(), "Logger") {
			c.pass.Reportf(call.Pos(), "global logger should not be used")
		}
	}
}

func (c *checker) contextInScope() bool {
	for i := len(c.stack) - 1; i >= 0; i-- {
		var ft *ast.FuncType
		switch f := c.stack[i].(type) {
		case *ast.FuncDecl:
			ft = f.Type
		case *ast.FuncLit:
			ft = f.Type
		default:
			continue
		}
		for _, p := range ft.Params.List {
			if len(p.Names) == 0 {
				continue
			}
			t := c.pass.TypesInfo.TypeOf(p.Type)
			if isNamed(t, "context", "Context") {
				return true
			}
			if ptr, ok := t.(*types.Pointer); ok && isNamed(ptr.Elem(), "net/http", "Request") {
				return true
			}
		}
	}
	return false
}

func (c *checker) message(e ast.Expr) {
	if c.StaticMsg && c.pass.TypesInfo.Types[e].Value == nil {
		c.pass.Reportf(e.Pos(), "message should be a string literal or a constant")
	}
	lit, ok := e.(*ast.BasicLit)
	if c.MsgStyle == "" || !ok || lit.Kind != token.STRING {
		return
	}
	if msg, err := strconv.Unquote(lit.Value); err == nil && styleReport(msg, c.MsgStyle) {
		c.pass.Reportf(e.Pos(), "message should be %s", c.MsgStyle)
	}
}

func styleReport(msg, style string) bool {
	msg = strings.TrimLeftFunc(msg, unicode.IsSpace)
	r0, n := utf8.DecodeRuneInString(msg)
	if n == len(msg) || !unicode.IsLetter(r0) {
		return false
	}
	r1, _ := utf8.DecodeRuneInString(msg[n:])
	if style == "lowercased" {
		return !unicode.IsLower(r0) && !unicode.IsUpper(r1) && !unicode.IsPunct(r1)
	}
	return !unicode.IsUpper(r0) && !unicode.IsUpper(r1)
}

func (c *checker) key(e ast.Expr) {
	name, known, isConst := "", false, false
	switch x := e.(type) {
	case *ast.BasicLit:
		if x.Kind == token.STRING {
			name, _ = strconv.Unquote(x.Value)
			known = true
		}
	case *ast.Ident:
		if obj, ok := c.pass.TypesInfo.Uses[x].(*types.Const); ok {
			isConst = true
			name, known = c.declaredLiteral(obj)
		}
	case *ast.SelectorExpr:
		_, isConst = c.pass.TypesInfo.Uses[x.Sel].(*types.Const)
	}
	if !isConst && c.NoRawKeys {
		at := e.Pos()
		if sel, ok := e.(*ast.SelectorExpr); ok {
			at = sel.Sel.Pos()
		}
		c.pass.Reportf(at, "the %q key should be a constant", name)
	}
	if !known {
		return
	}
	if c.KeyNamingCase != "" && !inCase(name, c.KeyNamingCase) {
		c.pass.Reportf(e.Pos(), "keys should be written in %s", caseName(c.KeyNamingCase))
	}
	if len(c.AllowedKeys) > 0 && !slices.Contains(c.AllowedKeys, name) {
		c.pass.Reportf(e.Pos(), "the %q key is not allowed and should not be used", name)
	}
	if slices.Contains(c.ForbiddenKeys, name) {
		c.pass.Reportf(e.Pos(), "the %q key is forbidden and should not be used", name)
	}
}
