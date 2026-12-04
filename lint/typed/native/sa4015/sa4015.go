// Package sa4015 is staticcheck's SA4015 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa4015

import (
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
	"github.com/versatile-sh/vxc/lint/typed/native/ir/irutil"
)

// Analyzer reports what staticcheck's SA4015 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA4015", "Calling functions like 'math.Ceil' on floats converted from integers doesn't do anything useful", checkMathIntRules)

var checkMathIntRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"math.Ceil":  pointlessIntMath,
		"math.Floor": pointlessIntMath,
		"math.IsNaN": pointlessIntMath,
		"math.Trunc": pointlessIntMath,
		"math.IsInf": pointlessIntMath,
	}
})

func pointlessIntMath(call *callcheck.Call) {
	if convertedFromInt(call.Args[0].Value) {
		call.Invalid(fmt.Sprintf("calling %s on a converted integer is pointless", irutil.CallName(call.Instr.Common())))
	}
}

func convertedFromInt(v callcheck.Value) bool {
	conv, ok := v.Value.(*ir.Convert)
	if !ok {
		return false
	}
	return typeutil.NewTypeSet(conv.X.Type()).All(func(t *types.Term) bool {
		b, ok := t.Type().Underlying().(*types.Basic)
		return ok && b.Info()&types.IsInteger != 0
	})
}
