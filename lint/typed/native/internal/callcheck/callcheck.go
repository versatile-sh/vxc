// Package callcheck is staticcheck's callcheck (v0.8.2) as vxc code, except that the Sites analyzer collects the call
// sites of every rule of every check made with New in one pass, and each check reads its own instead of walking again.
package callcheck

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Call is one call to a function a rule names, with its arguments; a rule marks it or an argument invalid.
type Call struct {
	Pass  *analysis.Pass
	Instr ir.CallInstruction
	Args  []*Argument

	Parent *ir.Function

	invalids []string
}

// Invalid reports msg at the call.
func (c *Call) Invalid(msg string) {
	c.invalids = append(c.invalids, msg)
}

// Argument is one argument of a Call, without its receiver and with a conversion to an interface looked through.
type Argument struct {
	Value    Value
	invalids []string
}

// Value is the IR value of an argument.
type Value struct {
	Value ir.Value
}

// Invalid reports msg at the argument.
func (arg *Argument) Invalid(msg string) {
	arg.invalids = append(arg.invalids, msg)
}

// Check is the rule of one function: it inspects a call and marks what is invalid.
type Check func(call *Call)

type rules struct {
	byName map[string]Check
	names  []string
}

var registry = struct {
	sync.RWMutex
	short  map[string]struct{}
	full   map[string]struct{}
	checks map[*analysis.Analyzer]func() rules
	filled map[*analysis.Analyzer]struct{}
}{
	short:  map[string]struct{}{},
	full:   map[string]struct{}{},
	checks: map[*analysis.Analyzer]func() rules{},
	filled: map[*analysis.Analyzer]struct{}{},
}

func fill() {
	registry.Lock()
	defer registry.Unlock()
	for a, get := range registry.checks {
		if _, ok := registry.filled[a]; ok {
			continue
		}
		registry.filled[a] = struct{}{}
		for _, full := range get().names {
			registry.full[full] = struct{}{}
			registry.short[shortName(full)] = struct{}{}
		}
	}
}

// New returns the analyzer of a call check named name, with the rules of each function by its full name, as
// typeutil.FuncName prints it; byName runs on first use. Its call sites come from Sites, shared by every check New made.
func New(name, doc string, byName func() map[string]Check) *analysis.Analyzer {
	get := sync.OnceValue(func() rules {
		m := byName()
		rs := rules{byName: m, names: make([]string, 0, len(m))}
		for full := range m {
			rs.names = append(rs.names, full)
		}
		slices.Sort(rs.names)
		return rs
	})
	a := &analysis.Analyzer{
		Name:     name,
		Doc:      doc,
		URL:      "https://staticcheck.dev/docs/checks/#" + name,
		Requires: []*analysis.Analyzer{Sites},
	}
	a.Run = func(pass *analysis.Pass) (any, error) {
		dispatch(pass, get(), pass.ResultOf[Sites].(*Index))
		return nil, nil
	}
	registry.Lock()
	defer registry.Unlock()
	registry.checks[a] = get
	return a
}

// Walking returns an analyzer that reports what a, made by New, reports, by walking every call instruction of every
// function itself as upstream's callcheck does; nil when New did not make a.
func Walking(a *analysis.Analyzer) *analysis.Analyzer {
	registry.RLock()
	get, ok := registry.checks[a]
	registry.RUnlock()
	if !ok {
		return nil
	}
	rs := get()
	short := map[string]struct{}{}
	for _, full := range rs.names {
		short[shortName(full)] = struct{}{}
	}
	return &analysis.Analyzer{
		Name:     a.Name,
		Doc:      a.Doc,
		URL:      a.URL,
		Requires: []*analysis.Analyzer{buildir.Analyzer},
		Run: func(pass *analysis.Pass) (any, error) {
			for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
				eachCall(fn, func(site ir.CallInstruction, callee *ir.Function) {
					obj, ok := callee.Object().(*types.Func)
					if !ok {
						return
					}
					if _, ok := short[obj.Name()]; !ok {
						return
					}
					if r, ok := rs.byName[typeutil.FuncName(obj)]; ok {
						apply(pass, r, site, callee)
					}
				})
			}
			return nil, nil
		},
	}
}

func shortName(full string) string { return full[strings.LastIndexByte(full, '.')+1:] }

// Site is a call instruction whose static callee is a function some rule names, with that function's full name.
type Site struct {
	Instr  ir.CallInstruction
	Callee *ir.Function
	Name   string
}

// Index holds the call sites of a package whose callee a rule names, in the order upstream visits them, and the
// positions of each function's sites in that order.
type Index struct {
	Sites  []Site
	byName map[string][]int
}

// Sites collects, in one pass over the call instructions of every source function, the call sites of the functions
// the rules of every check made with New name.
var Sites = &analysis.Analyzer{
	Name:       "callcheck",
	Doc:        "the call sites of the functions the call checks have rules for",
	Requires:   []*analysis.Analyzer{buildir.Analyzer},
	ResultType: reflect.TypeFor[*Index](),
	Run:        collect,
}

func collect(pass *analysis.Pass) (any, error) {
	fill()
	registry.RLock()
	defer registry.RUnlock()
	idx := &Index{byName: map[string][]int{}}
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		eachCall(fn, func(site ir.CallInstruction, callee *ir.Function) {
			obj, ok := callee.Object().(*types.Func)
			if !ok {
				return
			}
			if _, ok := registry.short[obj.Name()]; !ok {
				return
			}
			full := typeutil.FuncName(obj)
			if _, ok := registry.full[full]; !ok {
				return
			}
			idx.byName[full] = append(idx.byName[full], len(idx.Sites))
			idx.Sites = append(idx.Sites, Site{Instr: site, Callee: callee, Name: full})
		})
	}
	return idx, nil
}

func dispatch(pass *analysis.Pass, rs rules, idx *Index) {
	var order []int
	for _, full := range rs.names {
		order = append(order, idx.byName[full]...)
	}
	slices.Sort(order)
	for _, i := range order {
		s := idx.Sites[i]
		apply(pass, rs.byName[s.Name], s.Instr, s.Callee)
	}
}

func apply(pass *analysis.Pass, r Check, site ir.CallInstruction, callee *ir.Function) {
	var args []*Argument
	irargs := site.Common().Args
	if callee.Signature.Recv() != nil {
		irargs = irargs[1:]
	}
	for _, arg := range irargs {
		if iarg, ok := arg.(*ir.MakeInterface); ok {
			arg = iarg.X
		}
		args = append(args, &Argument{Value: Value{arg}})
	}
	call := &Call{
		Pass:   pass,
		Instr:  site,
		Args:   args,
		Parent: site.Parent(),
	}
	r(call)

	var astcall *ast.CallExpr
	switch source := site.Source().(type) {
	case *ast.CallExpr:
		astcall = source
	case *ast.DeferStmt:
		astcall = source.Call
	case *ast.GoStmt:
		astcall = source.Call
	case nil:
	default:
		panic(fmt.Sprintf("unhandled case %T", source))
	}

	for idx, arg := range call.Args {
		for _, e := range arg.invalids {
			switch {
			case astcall == nil:
				report(pass, site, e)
			case idx < len(astcall.Args):
				report(pass, astcall.Args[idx], e)
			default:
				report(pass, astcall.Args[0], e)
			}
		}
	}
	for _, e := range call.invalids {
		report(pass, call.Instr, e)
	}
}

type positioner interface{ Pos() token.Pos }

func report(pass *analysis.Pass, node positioner, message string) {
	var pos, end token.Pos
	switch n := node.(type) {
	case interface{ Source() ast.Node }:
		s := n.Source()
		if s == nil {
			panic(fmt.Sprintf("no valid position for reporting node %v", node))
		}
		pos, end = s.Pos(), s.End()
	case ast.Node:
		pos, end = n.Pos(), n.End()
	default:
		pos = n.Pos()
	}
	pass.Report(analysis.Diagnostic{Pos: pos, End: end, Message: message})
}

func eachCall(fn *ir.Function, cb func(site ir.CallInstruction, callee *ir.Function)) {
	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			if site, ok := instr.(ir.CallInstruction); ok {
				if g := site.Common().StaticCallee(); g != nil {
					cb(site, g)
				}
			}
		}
	}
}

// ExtractConstExpectKind returns the constant an argument is, through phis and conversions to an interface, when it
// has the kind given; otherwise nil.
func ExtractConstExpectKind(v Value, kind constant.Kind) *ir.Const {
	k := extractConst(v.Value)
	if k == nil || k.Value == nil || k.Value.Kind() != kind {
		return nil
	}
	return k
}

// ExtractConst returns the constant an argument is, through phis and conversions to an interface; otherwise nil.
func ExtractConst(v Value) *ir.Const {
	return extractConst(v.Value)
}

func extractConst(v ir.Value) *ir.Const {
	v = irutil.Flatten(v)
	switch v := v.(type) {
	case *ir.Const:
		return v
	case *ir.MakeInterface:
		return extractConst(v.X)
	default:
		return nil
	}
}
