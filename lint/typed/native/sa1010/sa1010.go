// Package sa1010 is staticcheck's SA1010 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1010

import (
	"fmt"
	"go/constant"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// Analyzer reports what staticcheck's SA1010 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1010", "'(*regexp.Regexp).FindAll' called with 'n == 0', which will always return zero results", checkRegexpFindAllRules)

var checkRegexpFindAllRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"(*regexp.Regexp).FindAll":                    repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllIndex":               repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllString":              repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllStringIndex":         repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllStringSubmatch":      repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllStringSubmatchIndex": repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllSubmatch":            repeatZeroTimes("a FindAll method", 1),
		"(*regexp.Regexp).FindAllSubmatchIndex":       repeatZeroTimes("a FindAll method", 1),
	}
})

func repeatZeroTimes(name string, arg int) callcheck.Check {
	return func(call *callcheck.Call) {
		arg := call.Args[arg]
		if k, ok := arg.Value.Value.(*ir.Const); ok && k.Value.Kind() == constant.Int {
			if v, ok := constant.Int64Val(k.Value); ok && v == 0 {
				arg.Invalid(fmt.Sprintf("calling %s with n == 0 will return no results, did you mean -1?", name))
			}
		}
	}
}
