// Package purity is staticcheck's purity facts (v0.8.2) as vxc code on vxc's IR: which functions are pure, exported by
// package as one page of facts and answered by object.
package purity

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Func is one pure function a page names: its object path and its name.
type Func struct{ Path, Name string }

// Page is the fact a package exports when some of its functions are pure.
type Page struct{ Funcs []Func }

// AFact marks Page as a fact.
func (*Page) AFact() {}

// Analyzer marks the pure functions of a package and results in the Lookup that answers whether any function is pure.
var Analyzer = &analysis.Analyzer{
	Name:       "vxc_purity",
	Doc:        "Mark pure functions",
	Run:        purity,
	Requires:   []*analysis.Analyzer{buildir.Analyzer},
	FactTypes:  []analysis.Fact{(*Page)(nil)},
	ResultType: reflect.TypeFor[*Lookup](),
}

type page struct {
	all   []Func
	named map[string][]Func
}

// Lookup answers whether a function is pure: one of the package, or one a page names.
type Lookup struct {
	pass  *analysis.Pass
	own   map[types.Object]bool
	mu    sync.Mutex
	pages map[*types.Package]*page
}

func (l *Lookup) page(pkg *types.Package) *page {
	l.mu.Lock()
	defer l.mu.Unlock()
	p, ok := l.pages[pkg]
	if ok {
		return p
	}
	p = &page{named: map[string][]Func{}}
	var fact Page
	if l.pass.ImportPackageFact(pkg, &fact) {
		p.all = fact.Funcs
		for _, f := range fact.Funcs {
			p.named[f.Name] = append(p.named[f.Name], f)
		}
	}
	l.pages[pkg] = p
	return p
}

func (l *Lookup) fact(obj types.Object) bool {
	if obj.Pkg() == l.pass.Pkg {
		return l.own[obj]
	}
	if obj.Pkg() == nil {
		return false
	}
	p := l.page(obj.Pkg())
	for _, f := range check.Pick(p.named[obj.Name()], p.all) {
		if found, err := objectpath.Object(obj.Pkg(), objectpath.Path(f.Path)); err == nil && found == obj {
			return true
		}
	}
	return false
}

// Pure reports whether fn is pure.
func (l *Lookup) Pure(fn *types.Func) bool { return l.fact(fn) }

// Objects returns every pure function a package has a fact for, resolved there; the oracle compares it with the
// facts of upstream.
func (l *Lookup) Objects(pkg *types.Package) []types.Object {
	var out []types.Object
	if pkg == l.pass.Pkg {
		for obj := range l.own {
			out = append(out, obj)
		}
		return out
	}
	for _, f := range l.page(pkg).all {
		if found, err := objectpath.Object(pkg, objectpath.Path(f.Path)); err == nil {
			out = append(out, found)
		}
	}
	return out
}

var pureStdlib = map[string]struct{}{
	"errors.New":                      {},
	"fmt.Errorf":                      {},
	"fmt.Sprintf":                     {},
	"fmt.Sprint":                      {},
	"sort.Reverse":                    {},
	"strings.Map":                     {},
	"strings.Repeat":                  {},
	"strings.Replace":                 {},
	"strings.Title":                   {},
	"strings.ToLower":                 {},
	"strings.ToLowerSpecial":          {},
	"strings.ToTitle":                 {},
	"strings.ToTitleSpecial":          {},
	"strings.ToUpper":                 {},
	"strings.ToUpperSpecial":          {},
	"strings.Trim":                    {},
	"strings.TrimFunc":                {},
	"strings.TrimLeft":                {},
	"strings.TrimLeftFunc":            {},
	"strings.TrimPrefix":              {},
	"strings.TrimRight":               {},
	"strings.TrimRightFunc":           {},
	"strings.TrimSpace":               {},
	"strings.TrimSuffix":              {},
	"(*net/http.Request).WithContext": {},
	"time.Now":                        {},
	"time.Parse":                      {},
	"time.ParseInLocation":            {},
	"time.Unix":                       {},
	"time.UnixMicro":                  {},
	"time.UnixMilli":                  {},
	"(time.Time).Add":                 {},
	"(time.Time).AddDate":             {},
	"(time.Time).After":               {},
	"(time.Time).Before":              {},
	"(time.Time).Clock":               {},
	"(time.Time).Compare":             {},
	"(time.Time).Date":                {},
	"(time.Time).Day":                 {},
	"(time.Time).Equal":               {},
	"(time.Time).Format":              {},
	"(time.Time).GoString":            {},
	"(time.Time).GobEncode":           {},
	"(time.Time).Hour":                {},
	"(time.Time).ISOWeek":             {},
	"(time.Time).In":                  {},
	"(time.Time).IsDST":               {},
	"(time.Time).IsZero":              {},
	"(time.Time).Local":               {},
	"(time.Time).Location":            {},
	"(time.Time).MarshalBinary":       {},
	"(time.Time).MarshalJSON":         {},
	"(time.Time).MarshalText":         {},
	"(time.Time).Minute":              {},
	"(time.Time).Month":               {},
	"(time.Time).Nanosecond":          {},
	"(time.Time).Round":               {},
	"(time.Time).Second":              {},
	"(time.Time).String":              {},
	"(time.Time).Sub":                 {},
	"(time.Time).Truncate":            {},
	"(time.Time).UTC":                 {},
	"(time.Time).Unix":                {},
	"(time.Time).UnixMicro":           {},
	"(time.Time).UnixMilli":           {},
	"(time.Time).UnixNano":            {},
	"(time.Time).Weekday":             {},
	"(time.Time).Year":                {},
	"(time.Time).YearDay":             {},
	"(time.Time).Zone":                {},
	"(time.Time).ZoneBounds":          {},
}

func purity(pass *analysis.Pass) (any, error) {
	seen := map[*ir.Function]struct{}{}
	l := &Lookup{pass: pass, own: map[types.Object]bool{}, pages: map[*types.Package]*page{}}
	irpkg := pass.ResultOf[buildir.Analyzer].(*buildir.IR).Pkg
	var check func(fn *ir.Function) (ret bool)
	check = func(fn *ir.Function) (ret bool) {
		if fn.Object() == nil {
			return false
		}
		if l.fact(fn.Object()) {
			return true
		}
		if fn.Pkg != irpkg {
			return false
		}
		if _, ok := seen[fn]; ok {
			return false
		}

		seen[fn] = struct{}{}
		defer func() {
			if ret {
				l.own[fn.Object()] = true
			}
		}()

		if irutil.IsStub(fn) {
			return false
		}

		if _, ok := pureStdlib[fn.Object().(*types.Func).FullName()]; ok {
			return true
		}

		if fn.Signature.Results().Len() == 0 {
			return false
		}

		var isBasic func(typ types.Type) bool
		isBasic = func(typ types.Type) bool {
			switch u := typ.Underlying().(type) {
			case *types.Basic:
				return true
			case *types.Struct:
				for field := range u.Fields() {
					if !isBasic(field.Type()) {
						return false
					}
				}
				return true
			default:
				return false
			}
		}

		for _, param := range fn.Params {
			if !isBasic(param.Type()) {
				return false
			}
		}

		if fn.Blocks == nil {
			return false
		}
		checkCall := func(common *ir.CallCommon) bool {
			if common.IsInvoke() {
				return false
			}
			builtin, ok := common.Value.(*ir.Builtin)
			if !ok {
				if common.StaticCallee() != fn {
					if common.StaticCallee() == nil {
						return false
					}
					if !check(common.StaticCallee()) {
						return false
					}
				}
			} else {
				switch builtin.Name() {
				case "len", "cap":
				default:
					return false
				}
			}
			return true
		}

		var isStackAddr func(ir.Value) bool
		isStackAddr = func(v ir.Value) bool {
			switch v := v.(type) {
			case *ir.Alloc:
				return !v.Heap
			case *ir.FieldAddr:
				return isStackAddr(v.X)
			default:
				return false
			}
		}
		for _, b := range fn.Blocks {
			for _, ins := range b.Instrs {
				switch ins := ins.(type) {
				case *ir.Call:
					if !checkCall(ins.Common()) {
						return false
					}
				case *ir.Defer:
					if !checkCall(&ins.Call) {
						return false
					}
				case *ir.Select:
					return false
				case *ir.Send:
					return false
				case *ir.Go:
					return false
				case *ir.Panic:
					return false
				case *ir.Store:
					if !isStackAddr(ins.Addr) {
						return false
					}
				case *ir.FieldAddr:
					if !isStackAddr(ins.X) {
						return false
					}
				case *ir.Alloc:
					if ins.Heap {
						return false
					}
				case *ir.Load:
					if !isStackAddr(ins.X) {
						return false
					}
				}
			}
		}
		return true
	}
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		check(fn)
	}

	enc := new(objectpath.Encoder)
	var fact Page
	for obj := range l.own {
		if path, err := enc.For(obj); err == nil {
			fact.Funcs = append(fact.Funcs, Func{string(path), obj.Name()})
		}
	}
	if len(fact.Funcs) > 0 {
		slices.SortFunc(fact.Funcs, func(a, b Func) int { return strings.Compare(a.Path, b.Path) })
		pass.ExportPackageFact(&fact)
	}
	return l, nil
}

// MayHaveSideEffects reports whether evaluating e may have side effects, as upstream's code.MayHaveSideEffects decides
// it with purity facts: a call may, unless it calls len, cap or a pure function with arguments that have none.
func MayHaveSideEffects(info *types.Info, e ast.Expr, pure *Lookup) bool {
	switch e := e.(type) {
	case *ast.BadExpr:
		return true
	case *ast.Ellipsis:
		return MayHaveSideEffects(info, e.Elt, pure)
	case *ast.FuncLit:
		return false
	case *ast.ArrayType, *ast.StructType, *ast.FuncType, *ast.InterfaceType, *ast.MapType, *ast.ChanType:
		return false
	case *ast.BasicLit:
		return false
	case *ast.BinaryExpr:
		return MayHaveSideEffects(info, e.X, pure) || MayHaveSideEffects(info, e.Y, pure)
	case *ast.CallExpr:
		if pure == nil {
			return true
		}
		switch obj := typeutil.Callee(info, e).(type) {
		case *types.Func:
			if !pure.Pure(obj) {
				return true
			}
		case *types.Builtin:
			switch obj.Name() {
			case "len", "cap":
			default:
				return true
			}
		default:
			return true
		}
		for _, arg := range e.Args {
			if MayHaveSideEffects(info, arg, pure) {
				return true
			}
		}
		return false
	case *ast.CompositeLit:
		if MayHaveSideEffects(info, e.Type, pure) {
			return true
		}
		for _, elt := range e.Elts {
			if MayHaveSideEffects(info, elt, pure) {
				return true
			}
		}
		return false
	case *ast.Ident:
		return false
	case *ast.IndexExpr:
		return MayHaveSideEffects(info, e.X, pure) || MayHaveSideEffects(info, e.Index, pure)
	case *ast.IndexListExpr:
		if MayHaveSideEffects(info, e.X, pure) {
			return true
		}
		for _, idx := range e.Indices {
			if MayHaveSideEffects(info, idx, pure) {
				return true
			}
		}
		return false
	case *ast.KeyValueExpr:
		return MayHaveSideEffects(info, e.Key, pure) || MayHaveSideEffects(info, e.Value, pure)
	case *ast.SelectorExpr:
		return MayHaveSideEffects(info, e.X, pure)
	case *ast.SliceExpr:
		return MayHaveSideEffects(info, e.X, pure) ||
			MayHaveSideEffects(info, e.Low, pure) ||
			MayHaveSideEffects(info, e.High, pure) ||
			MayHaveSideEffects(info, e.Max, pure)
	case *ast.StarExpr:
		return MayHaveSideEffects(info, e.X, pure)
	case *ast.TypeAssertExpr:
		return MayHaveSideEffects(info, e.X, pure)
	case *ast.UnaryExpr:
		if MayHaveSideEffects(info, e.X, pure) {
			return true
		}
		return e.Op == token.ARROW || e.Op == token.AND
	case *ast.ParenExpr:
		return MayHaveSideEffects(info, e.X, pure)
	case nil:
		return false
	default:
		panic(fmt.Sprintf("internal error: unhandled type %T", e))
	}
}
