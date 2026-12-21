// Package sa5012 is staticcheck's SA5012: an odd-sized slice passed to a function that expects an even number of
// elements; which parameters expect one is a fact, exported by package as one page and answered by object.
package sa5012

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"iter"
	"reflect"
	"slices"
	"strings"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/objectpath"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/irreport"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/buildir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports a slice of statically known odd length passed to a parameter that has to have an even number of
// elements.
var Analyzer = &analysis.Analyzer{
	Name:     "SA5012",
	Doc:      "Passing odd-sized slice to function expecting even size",
	URL:      "https://staticcheck.dev/docs/checks/#SA5012",
	Requires: []*analysis.Analyzer{buildir.Analyzer, Facts},
	Run:      run,
}

// Param is one parameter a page names: its object path and its name.
type Param struct{ Path, Name string }

// Page is the fact a package exports when some parameters of its functions need an even number of elements.
type Page struct{ Params []Param }

// AFact marks Page as a fact.
func (*Page) AFact() {}

// Facts finds the slice parameters of a package that need an even number of elements and results in the Lookup that
// answers it for any parameter.
var Facts = &analysis.Analyzer{
	Name:       "vxc_evenelements",
	Doc:        "find the slice parameters that need an even number of elements",
	Run:        facts,
	Requires:   []*analysis.Analyzer{buildir.Analyzer},
	FactTypes:  []analysis.Fact{(*Page)(nil)},
	ResultType: reflect.TypeFor[*Lookup](),
}

type page struct {
	all   []Param
	named map[string][]Param
}

// Lookup answers whether a parameter needs an even number of elements: one of the package, or one a page names.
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
	p = &page{named: map[string][]Param{}}
	var fact Page
	if l.pass.ImportPackageFact(pkg, &fact) {
		p.all = fact.Params
		for _, f := range fact.Params {
			p.named[f.Name] = append(p.named[f.Name], f)
		}
	}
	l.pages[pkg] = p
	return p
}

// Even reports whether param needs an even number of elements.
func (l *Lookup) Even(param types.Object) bool {
	if param.Pkg() == l.pass.Pkg {
		return l.own[param]
	}
	if param.Pkg() == nil {
		return false
	}
	p := l.page(param.Pkg())
	for _, f := range check.Pick(p.named[param.Name()], p.all) {
		if found, err := objectpath.Object(param.Pkg(), objectpath.Path(f.Path)); err == nil && found == param {
			return true
		}
	}
	return false
}

// Objects returns every parameter of a package that needs an even number of elements, resolved there; the oracle
// compares it with the facts of upstream.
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

func all[T any](seq iter.Seq[T], fn func(T) bool) bool {
	for v := range seq {
		if !fn(v) {
			return false
		}
	}
	return true
}

func facts(pass *analysis.Pass) (any, error) {
	l := &Lookup{pass: pass, own: map[types.Object]bool{}, pages: map[*types.Package]*page{}}
	findSliceLenChecks(pass, l)
	findIndirectSliceLenChecks(pass, l)
	enc := new(objectpath.Encoder)
	var fact Page
	for obj := range l.own {
		if path, err := enc.For(obj); err == nil {
			fact.Params = append(fact.Params, Param{string(path), obj.Name()})
		}
	}
	if len(fact.Params) > 0 {
		slices.SortFunc(fact.Params, func(a, b Param) int { return strings.Compare(a.Path, b.Path) })
		pass.ExportPackageFact(&fact)
	}
	return l, nil
}

func run(pass *analysis.Pass) (any, error) {
	flagSliceLens(pass, pass.ResultOf[Facts].(*Lookup))
	return nil, nil
}

func findSliceLength(v ir.Value) int {

	v = irutil.Flatten(v)
	val := func(v ir.Value) int {
		if v, ok := v.(*ir.Const); ok {
			return int(v.Int64())
		}
		return -1
	}
	switch v := v.(type) {
	case *ir.Slice:
		low := 0
		high := -1
		if v.Low != nil {
			low = val(v.Low)
		}
		if v.High != nil {
			high = val(v.High)
		} else {
			switch vv := v.X.(type) {
			case *ir.Alloc:
				high = int(typeutil.Dereference(vv.Type()).Underlying().(*types.Array).Len())
			case *ir.Slice:
				high = findSliceLength(vv)
			}
		}
		if low == -1 || high == -1 {
			return -1
		}
		return high - low
	default:
		return -1
	}
}

func flagSliceLens(pass *analysis.Pass, l *Lookup) {

	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
			for _, instr := range b.Instrs {
				call, ok := instr.(ir.CallInstruction)
				if !ok {
					continue
				}
				callee := call.Common().StaticCallee()
				if callee == nil {
					continue
				}
				for argi, arg := range call.Common().Args {
					if callee.Signature.Recv() != nil {
						if argi == 0 {
							continue
						}
						argi--
					}

					_, ok := arg.Type().Underlying().(*types.Slice)
					if !ok {
						continue
					}
					param := callee.Signature.Params().At(argi)
					if !l.Even(param) {
						continue
					}

					if n := findSliceLength(arg); n > -1 && n%2 != 0 {
						src := call.Source().(*ast.CallExpr).Args[argi]
						sig := call.Common().Signature()
						var label string
						if argi == sig.Params().Len()-1 && sig.Variadic() {
							label = "variadic argument"
						} else {
							label = "argument"
						}
						irreport.Report(pass, src, fmt.Sprintf("%s %q is expected to have even number of elements, but has %d elements", label, param.Name(), n))
					}
				}
			}
		}
	}
}

func findSliceLenChecks(pass *analysis.Pass, l *Lookup) {
	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		for _, b := range fn.Blocks {
			ifi, ok := b.Control().(*ir.If)
			if !ok {
				continue
			}
			cmp, ok := ifi.Cond.(*ir.BinOp)
			if !ok || cmp.Op != token.NEQ && cmp.Op != token.EQL || !all(fn.Returns(), b.Dominates) {
				continue
			}
			var needle uint64
			switch cmp.Op {
			case token.NEQ:
				needle = 0
			case token.EQL:
				needle = 1
			default:
				continue
			}

			rem, ok1 := cmp.X.(*ir.BinOp)
			k, ok2 := cmp.Y.(*ir.Const)
			if ok1 != ok2 {
				continue
			}
			if !ok1 {
				rem, ok1 = cmp.Y.(*ir.BinOp)
				k, ok2 = cmp.X.(*ir.Const)
			}
			if !ok1 || !ok2 || rem.Op != token.REM || k.Value.Kind() != constant.Int || k.Uint64() != needle {
				continue
			}
			k, ok = rem.Y.(*ir.Const)
			if !ok || k.Value.Kind() != constant.Int || k.Uint64() != 2 {
				continue
			}

			call, ok := rem.X.(*ir.Call)
			if !ok || !irutil.IsCallTo(call.Common(), "len") {
				continue
			}

			param, ok := call.Call.Args[0].(*ir.Parameter)
			if !ok {
				continue
			}
			if !typeutil.All(param.Type(), typeutil.IsSlice) {
				continue
			}

			if _, ok := b.Succs[0].Control().(*ir.Panic); !ok {
				continue
			}

			l.own[param.Object()] = true
		}
	}
}

func findIndirectSliceLenChecks(pass *analysis.Pass, l *Lookup) {
	seen := map[*ir.Function]struct{}{}

	var doFunction func(fn *ir.Function)
	doFunction = func(fn *ir.Function) {
		if _, ok := seen[fn]; ok {
			return
		}
		seen[fn] = struct{}{}

		for _, b := range fn.Blocks {
			dominates := false
			for _, instr := range b.Instrs {
				call, ok := instr.(*ir.Call)
				if !ok {
					continue
				}
				callee := call.Call.StaticCallee()
				if callee == nil {
					continue
				}
				if !dominates {
					if !all(fn.Returns(), b.Dominates) {
						break
					}
					dominates = true
				}

				if callee.Pkg == fn.Pkg || callee.Pkg == nil {
					doFunction(callee)
				}

				for argi, arg := range call.Call.Args {
					if callee.Signature.Recv() != nil {
						if argi == 0 {
							continue
						}
						argi--
					}

					param, ok := arg.(*ir.Parameter)
					if !ok {
						continue
					}
					if !typeutil.All(param.Type(), typeutil.IsSlice) {
						continue
					}

					sigParams := callee.Signature.Params()

					if !l.Even(sigParams.At(argi)) {
						continue
					}
					l.own[param.Object()] = true
				}
			}
		}
	}

	for _, fn := range pass.ResultOf[buildir.Analyzer].(*buildir.IR).SrcFuncs {
		doFunction(fn)
	}
}
