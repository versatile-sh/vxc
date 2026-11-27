// Package sa1028 is staticcheck's SA1028 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1028

import (
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// Analyzer reports what staticcheck's SA1028 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1028", "'sort.Slice' can only be used on slices", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"sort.Slice":         check,
		"sort.SliceIsSorted": check,
		"sort.SliceStable":   check,
	}
})

func check(call *callcheck.Call) {
	c := call.Instr.Common().StaticCallee()
	arg := call.Args[0]

	T := arg.Value.Value.Type().Underlying()
	switch T.(type) {
	case *types.Interface:
		if k, ok := arg.Value.Value.(*ir.Const); ok && k.Value == nil {
			arg.Invalid(fmt.Sprintf("cannot call %s on nil literal", c))
		}
	case *types.Slice:
	default:
		arg.Invalid(fmt.Sprintf("%s must only be called on slices, was called on %s", c, T))
	}
}
