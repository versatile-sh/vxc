// Package sa1026 is staticcheck's SA1026 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1026

import (
	"errors"
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck/fakejson"
	"github.com/versatile-sh/vxc/tools/staticcheck/staticcheck/fakexml"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1026 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1026", "Cannot marshal channels or functions", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"encoding/json.Marshal":           checkJSON,
		"encoding/json.MarshalIndent":     checkJSON,
		"encoding/xml.Marshal":            checkXML,
		"encoding/xml.MarshalIndent":      checkXML,
		"(*encoding/json.Encoder).Encode": checkJSON,
		"(*encoding/xml.Encoder).Encode":  checkXML,
	}
})

func checkJSON(call *callcheck.Call) {
	arg := call.Args[0]
	T := arg.Value.Value.Type()
	if err := fakejson.Marshal(T); err != nil {
		typ := types.TypeString(err.Type, types.RelativeTo(call.Parent.Pkg.Pkg))
		if err.Path == "x" {
			arg.Invalid(fmt.Sprintf("trying to marshal unsupported type %s", typ))
		} else {
			arg.Invalid(fmt.Sprintf("trying to marshal unsupported type %s, via %s", typ, err.Path))
		}
	}
}

func checkXML(call *callcheck.Call) {
	arg := call.Args[0]
	T := arg.Value.Value.Type()
	if err := fakexml.Marshal(T); err != nil {
		var unsupported *fakexml.UnsupportedTypeError
		var cyclic *fakexml.CyclicTypeError
		switch {
		case errors.As(err, &unsupported):
			typ := types.TypeString(unsupported.Type, types.RelativeTo(call.Parent.Pkg.Pkg))
			if unsupported.Path == "x" {
				arg.Invalid(fmt.Sprintf("trying to marshal unsupported type %s", typ))
			} else {
				arg.Invalid(fmt.Sprintf("trying to marshal unsupported type %s, via %s", typ, unsupported.Path))
			}
		case errors.As(err, &cyclic):
			typ := types.TypeString(cyclic.Type, types.RelativeTo(call.Parent.Pkg.Pkg))
			if cyclic.Path == "x" {
				arg.Invalid(fmt.Sprintf("trying to marshal cyclic type %s", typ))
			} else {
				arg.Invalid(fmt.Sprintf("trying to marshal cyclic type %s, via %s", typ, cyclic.Path))
			}
		}
	}
}
