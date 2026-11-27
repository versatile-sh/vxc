// Package sa1000 is staticcheck's SA1000 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1000

import (
	"go/constant"
	"regexp"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1000 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1000", "Invalid regular expression", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"regexp.MustCompile": check,
		"regexp.Compile":     check,
		"regexp.Match":       check,
		"regexp.MatchReader": check,
		"regexp.MatchString": check,
	}
})

func check(call *callcheck.Call) {
	arg := call.Args[0]
	if c := callcheck.ExtractConstExpectKind(arg.Value, constant.String); c != nil {
		s := constant.StringVal(c.Value)
		if _, err := regexp.Compile(s); err != nil {
			arg.Invalid(err.Error())
		}
	}
}
