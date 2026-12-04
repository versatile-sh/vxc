// Package sa5009 is staticcheck's SA5009 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa5009

import (
	"fmt"
	"go/constant"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/printf"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"
)

// Analyzer reports what staticcheck's SA5009 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA5009", "Invalid Printf call", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"fmt.Errorf":                  func(call *callcheck.Call) { check(call, 0, 1) },
		"fmt.Printf":                  func(call *callcheck.Call) { check(call, 0, 1) },
		"fmt.Sprintf":                 func(call *callcheck.Call) { check(call, 0, 1) },
		"fmt.Fprintf":                 func(call *callcheck.Call) { check(call, 1, 2) },
		"golang.org/x/xerrors.Errorf": func(call *callcheck.Call) { check(call, 0, 1) },
	}
})

type verbFlag int

const (
	isInt verbFlag = 1 << iota
	isBool
	isFP
	isString
	isPointer
	isPseudoPointer
	isSlice
	isAny
	noRecurse
)

var verbs = [...]verbFlag{
	'b': isPseudoPointer | isInt | isFP,
	'c': isInt,
	'd': isPseudoPointer | isInt,
	'e': isFP,
	'E': isFP,
	'f': isFP,
	'F': isFP,
	'g': isFP,
	'G': isFP,
	'o': isPseudoPointer | isInt,
	'O': isPseudoPointer | isInt,
	'p': isSlice | isPointer | noRecurse,
	'q': isInt | isString,
	's': isString,
	't': isBool,
	'T': isAny,
	'U': isInt,
	'v': isAny,
	'X': isPseudoPointer | isInt | isFP | isString,
	'x': isPseudoPointer | isInt | isFP | isString,
}

func check(call *callcheck.Call, fIdx, vIdx int) {
	f := call.Args[fIdx]
	var args []ir.Value
	switch v := call.Args[vIdx].Value.Value.(type) {
	case *ir.Slice:
		var ok bool
		args, ok = irutil.Vararg(v)
		if !ok {
			return
		}
	case *ir.Const:
	default:
		return
	}
	checkImpl(f, f.Value.Value, args)
}

func checkImpl(carg *callcheck.Argument, f ir.Value, args []ir.Value) {
	var msCache *typeutil.MethodSetCache
	if f.Parent() != nil {
		msCache = &f.Parent().Prog.MethodSets
	}

	tc := &typeChecker{msCache: msCache}

	k, ok := irutil.Flatten(f).(*ir.Const)
	if !ok {
		return
	}
	actions, err := printf.Parse(constant.StringVal(k.Value))
	if err != nil {
		carg.Invalid("couldn't parse format string")
		return
	}

	ptr := 1
	hasExplicit := false

	checkStar := func(verb printf.Verb, star printf.Argument) bool {
		if star, ok := star.(printf.Star); ok {
			idx := 0
			if star.Index == -1 {
				idx = ptr
				ptr++
			} else {
				hasExplicit = true
				idx = star.Index
				ptr = star.Index + 1
			}
			if idx == 0 {
				carg.Invalid(fmt.Sprintf("Printf format %s reads invalid arg 0; indices are 1-based", verb.Raw))
				return false
			}
			if idx > len(args) {
				carg.Invalid(
					fmt.Sprintf("Printf format %s reads arg #%d, but call has only %d args",
						verb.Raw, idx, len(args)))
				return false
			}
			if arg, ok := args[idx-1].(*ir.MakeInterface); ok {
				if !isInfo(arg.X.Type(), types.IsInteger) {
					carg.Invalid(fmt.Sprintf("Printf format %s reads non-int arg #%d as argument of *", verb.Raw, idx))
				}
			}
		}
		return true
	}

	for _, action := range actions {
		verb, ok := action.(printf.Verb)
		if !ok {
			continue
		}

		if !checkStar(verb, verb.Width) || !checkStar(verb, verb.Precision) {
			return
		}

		off := ptr
		if verb.Value != -1 {
			hasExplicit = true
			off = verb.Value
		}
		if off > len(args) {
			carg.Invalid(
				fmt.Sprintf("Printf format %s reads arg #%d, but call has only %d args",
					verb.Raw, off, len(args)))
			return
		} else if verb.Value == 0 && verb.Letter != '%' {
			carg.Invalid(fmt.Sprintf("Printf format %s reads invalid arg 0; indices are 1-based", verb.Raw))
			return
		} else if off != 0 {
			arg, ok := args[off-1].(*ir.MakeInterface)
			if ok {
				if !tc.checkType(verb.Letter, arg.X.Type(), true) {
					carg.Invalid(fmt.Sprintf("Printf format %s has arg #%d of wrong type %s",
						verb.Raw, ptr, args[ptr-1].(*ir.MakeInterface).X.Type()))
					return
				}
			}
		}

		switch verb.Value {
		case -1:
			ptr++
		case 0:
		default:
			ptr = verb.Value + 1
		}
	}

	if !hasExplicit && ptr <= len(args) {
		carg.Invalid(fmt.Sprintf("Printf call needs %d args but has %d args", ptr-1, len(args)))
	}
}

func elem(T types.Type, verb rune) ([]types.Type, bool) {
	if verbs[verb]&noRecurse != 0 {
		return []types.Type{T}, false
	}
	switch T := T.(type) {
	case *types.Slice:
		if verbs[verb]&isSlice != 0 {
			return []types.Type{T}, false
		}
		if verbs[verb]&isString != 0 && types.Identical(T.Elem().Underlying(), types.Typ[types.Byte]) {
			return []types.Type{T}, false
		}
		return []types.Type{T.Elem()}, true
	case *types.Map:
		key := T.Key()
		val := T.Elem()
		return []types.Type{key, val}, true
	case *types.Struct:
		out := make([]types.Type, 0, T.NumFields())
		for field := range T.Fields() {
			out = append(out, field.Type())
		}
		return out, true
	case *types.Array:
		return []types.Type{T.Elem()}, true
	default:
		return []types.Type{T}, false
	}
}

func isInfo(T types.Type, info types.BasicInfo) bool {
	basic, ok := T.Underlying().(*types.Basic)
	return ok && basic.Info()&info != 0
}

func isFormatter(T types.Type, ms *types.MethodSet) bool {
	sel := ms.Lookup(nil, "Format")
	if sel == nil {
		return false
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.Params().Len() != 2 {
		return false
	}
	if sig.Results().Len() != 0 {
		return false
	}
	return true
}

type typeChecker struct {
	msCache *typeutil.MethodSetCache
	seen    typeutil.Map[struct{}]
}

func (c *typeChecker) checkType(verb rune, T types.Type, top bool) bool {
	if top {
		c.seen = typeutil.Map[struct{}]{}
	}
	if _, ok := c.seen.At(T); ok {
		return true
	}
	c.seen.Set(T, struct{}{})
	if int(verb) >= len(verbs) {
		return true
	}

	flags := verbs[verb]
	if flags == 0 {
		return true
	}

	ms := c.msCache.MethodSet(T)
	if isFormatter(T, ms) {
		return true
	}

	if flags&isString != 0 && (types.Implements(T, knowledge.Interfaces()["fmt.Stringer"]) || types.Implements(T, knowledge.Interfaces()["error"])) {
		return true
	}

	T = T.Underlying()
	if flags&(isPointer|isPseudoPointer) == 0 && top {
		T = typeutil.Dereference(T)
	}
	if flags&isPseudoPointer != 0 && top {
		t := typeutil.Dereference(T)
		if _, ok := t.Underlying().(*types.Struct); ok {
			T = t
		}
	}

	if _, ok := T.(*types.Interface); ok {
		return true
	}

	var info types.BasicInfo
	if flags&isInt != 0 {
		info |= types.IsInteger
	}
	if flags&isBool != 0 {
		info |= types.IsBoolean
	}
	if flags&isFP != 0 {
		info |= types.IsFloat | types.IsComplex
	}
	if flags&isString != 0 {
		info |= types.IsString
	}

	if info != 0 && isInfo(T, info) {
		return true
	}

	if flags&isString != 0 {
		isStringyElem := func(typ types.Type) bool {
			if typ, ok := typ.Underlying().(*types.Basic); ok {
				return typ.Kind() == types.Byte
			}
			return false
		}
		switch T := T.(type) {
		case *types.Slice:
			if isStringyElem(T.Elem()) {
				return true
			}
		case *types.Array:
			if isStringyElem(T.Elem()) {
				return true
			}
		}
		if types.Implements(T, knowledge.Interfaces()["fmt.Stringer"]) || types.Implements(T, knowledge.Interfaces()["error"]) {
			return true
		}
	}

	if flags&isPointer != 0 && typeutil.MaybePointerLike(T) {
		return true
	}
	if flags&isPseudoPointer != 0 {
		switch U := T.Underlying().(type) {
		case *types.Pointer:
			if !top {
				return true
			}

			if _, ok := U.Elem().Underlying().(*types.Struct); !ok {
				return true
			}
		case *types.Chan, *types.Signature:
			return true
		case *types.Basic:
			if U.Kind() == types.UnsafePointer {
				return true
			}
		case *types.Interface:
			panic("unreachable")
		default:
		}
	}

	if flags&isSlice != 0 {
		if _, ok := T.(*types.Slice); ok {
			return true
		}
	}

	if flags&isAny != 0 {
		return true
	}

	elems, ok := elem(T.Underlying(), verb)
	if !ok {
		return false
	}
	for _, elem := range elems {
		if !c.checkType(verb, elem, false) {
			return false
		}
	}

	return true
}
