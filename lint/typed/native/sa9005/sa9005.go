// Package sa9005 is staticcheck's SA9005 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa9005

import (
	"fmt"
	"go/types"
	"sync"

	"github.com/versatile-sh/vxc/tools/staticcheck/go/types/typeutil"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"
)

// Analyzer reports what staticcheck's SA9005 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA9005", "Trying to marshal a struct with no public fields nor custom marshaling", rules)

var rules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"encoding/json.Marshal":           marshalCheck(knowledge.Arg("json.Marshal.v"), "MarshalJSON", "MarshalText"),
		"encoding/json.MarshalIndent":     marshalCheck(knowledge.Arg("json.MarshalIndent.v"), "MarshalJSON", "MarshalText"),
		"encoding/xml.Marshal":            marshalCheck(knowledge.Arg("xml.Marshal.v"), "MarshalXML", "MarshalText"),
		"encoding/xml.MarshalIndent":      marshalCheck(knowledge.Arg("xml.MarshalIndent.v"), "MarshalXML", "MarshalText"),
		"(*encoding/json.Encoder).Encode": marshalCheck(knowledge.Arg("(*encoding/json.Encoder).Encode.v"), "MarshalJSON", "MarshalText"),
		"(*encoding/xml.Encoder).Encode":  marshalCheck(knowledge.Arg("(*encoding/xml.Encoder).Encode.v"), "MarshalXML", "MarshalText"),

		"encoding/json.Unmarshal":         marshalCheck(knowledge.Arg("json.Unmarshal.v"), "UnmarshalJSON", "UnmarshalText"),
		"encoding/xml.Unmarshal":          marshalCheck(knowledge.Arg("xml.Unmarshal.v"), "UnmarshalXML", "UnmarshalText"),
		"(*encoding/json.Decoder).Decode": marshalCheck(knowledge.Arg("(*encoding/json.Decoder).Decode.v"), "UnmarshalJSON", "UnmarshalText"),
		"(*encoding/xml.Decoder).Decode":  marshalCheck(knowledge.Arg("(*encoding/xml.Decoder).Decode.v"), "UnmarshalXML", "UnmarshalText"),
	}
})

func marshalCheck(argN int, meths ...string) callcheck.Check {
	return func(call *callcheck.Call) {
		arg := call.Args[argN]
		T := arg.Value.Value.Type()
		st, ok := typeutil.Dereference(T).Underlying().(*types.Struct)
		if !ok {
			return
		}
		if st.NumFields() == 0 {
			return
		}
		fields := typeutil.FlattenFields(st)
		for _, field := range fields {
			if field.Var.Exported() {
				return
			}
		}
		ms := call.Instr.Parent().Prog.MethodSets.MethodSet(T)
		for _, meth := range meths {
			if ms.Lookup(nil, meth) != nil {
				return
			}
		}
		if _, generated := check.NewReporter(call.Pass).Generator(call.Instr.Pos()); generated {
			return
		}
		arg.Invalid(fmt.Sprintf("struct type '%s' doesn't have any exported fields, nor custom marshaling", typeutil.Dereference(T)))
	}
}
