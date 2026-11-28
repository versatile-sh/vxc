// Package sa1029 is staticcheck's SA1029 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1029

import (
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1029 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1029", "Inappropriate key in call to 'context.WithValue'", checkWithValueKeyRules)

var checkWithValueKeyRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"context.WithValue": checkWithValueKey,
	}
})

func checkWithValueKey(call *callcheck.Call) {
	arg := call.Args[1]
	T := arg.Value.Value.Type()
	if typ, ok := types.Unalias(T).(*types.Basic); ok {
		if _, ok := T.(*types.Alias); ok {
			arg.Invalid(
				fmt.Sprintf("should not use built-in type %s (via alias %s) as key for value; define your own type to avoid collisions", typ, types.TypeString(T, types.RelativeTo(call.Pass.Pkg))))
		} else {
			arg.Invalid(
				fmt.Sprintf("should not use built-in type %s as key for value; define your own type to avoid collisions", typ))
		}
	}
	if s, ok := T.(*types.Struct); ok && s.NumFields() == 0 {
		arg.Invalid("should not use empty anonymous struct as key for value; define your own type to avoid collisions")
	} else if !types.Comparable(T) {
		arg.Invalid(fmt.Sprintf("keys used with context.WithValue must be comparable, but type %s is not comparable", T))
	}
}
