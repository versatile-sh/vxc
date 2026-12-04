// Package sa6002 is staticcheck's SA6002 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa6002

import (
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
)

// Analyzer reports what staticcheck's SA6002 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA6002", "Storing non-pointer values in 'sync.Pool' allocates memory", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"(*sync.Pool).Put": func(call *callcheck.Call) {
			arg := call.Args[knowledge.Arg("(*sync.Pool).Put.x")]
			typ := arg.Value.Value.Type()
			_, isSlice := typ.Underlying().(*types.Slice)
			if !typeutil.MaybePointerLike(typ) || isSlice {
				arg.Invalid("argument should be pointer-like to avoid allocations")
			}
		},
	}
})
