// Package sa1007 is staticcheck's SA1007 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1007

import (
	"fmt"
	"go/constant"
	"net/url"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
)

// Analyzer reports what staticcheck's SA1007 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1007", "Invalid URL in 'net/url.Parse'", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"net/url.Parse": func(call *callcheck.Call) {
			arg := call.Args[knowledge.Arg("net/url.Parse.rawurl")]
			if c := callcheck.ExtractConstExpectKind(arg.Value, constant.String); c != nil {
				s := constant.StringVal(c.Value)
				_, err := url.Parse(s)
				if err != nil {
					arg.Invalid(fmt.Sprintf("%q is not a valid URL: %s", s, err))
				}
			}
		},
	}
})
