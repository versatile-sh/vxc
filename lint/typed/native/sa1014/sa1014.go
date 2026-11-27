// Package sa1014 is staticcheck's SA1014 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1014

import (
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
)

// Analyzer reports what staticcheck's SA1014 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1014", "Non-pointer value passed to 'Unmarshal' or 'Decode'", checkUnmarshalPointerRules)

var checkUnmarshalPointerRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"encoding/xml.Unmarshal":                unmarshalPointer("xml.Unmarshal", 1),
		"(*encoding/xml.Decoder).Decode":        unmarshalPointer("Decode", 0),
		"(*encoding/xml.Decoder).DecodeElement": unmarshalPointer("DecodeElement", 0),
		"encoding/json.Unmarshal":               unmarshalPointer("json.Unmarshal", 1),
		"(*encoding/json.Decoder).Decode":       unmarshalPointer("Decode", 0),
	}
})

func unmarshalPointer(name string, arg int) callcheck.Check {
	return func(call *callcheck.Call) {
		if !pointer(call.Args[arg].Value) {
			call.Args[arg].Invalid(fmt.Sprintf("%s expects to unmarshal into a pointer, but the provided value is not a pointer", name))
		}
	}
}

func pointer(v callcheck.Value) bool {
	switch v.Value.Type().Underlying().(type) {
	case *types.Pointer, *types.Interface:
		return true
	}
	return false
}
