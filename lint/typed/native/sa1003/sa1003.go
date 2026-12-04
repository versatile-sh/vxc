// Package sa1003 is staticcheck's SA1003 (honnef.co/go/tools v0.8.2) as vxc code, on vxc's IR and shared call dispatch.
package sa1003

import (
	"fmt"
	"go/token"
	"go/types"
	"go/version"
	"sync"

	"github.com/versatile-sh/vxc/lint/typed/native/internal/callcheck"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/check"
	"github.com/versatile-sh/vxc/lint/typed/native/internal/knowledge"

	"golang.org/x/tools/go/analysis"
)

// Analyzer reports what staticcheck's SA1003 reports, from the call sites callcheck.Sites collects.
var Analyzer = callcheck.New("SA1003", "Unsupported argument to functions in 'encoding/binary'", checkEncodingBinaryRules)

var checkEncodingBinaryRules = sync.OnceValue(func() map[string]callcheck.Check {
	return map[string]callcheck.Check{
		"encoding/binary.Write": func(call *callcheck.Call) {
			arg := call.Args[knowledge.Arg("encoding/binary.Write.data")]
			if !canBinaryMarshal(call.Pass, call.Parent.Pos(), arg.Value) {
				arg.Invalid(fmt.Sprintf("value of type %s cannot be used with binary.Write", arg.Value.Value.Type()))
			}
		},
	}
})

func canBinaryMarshal(pass *analysis.Pass, pos token.Pos, v callcheck.Value) bool {
	typ := v.Value.Type().Underlying()
	if ttyp, ok := typ.(*types.Pointer); ok {
		typ = ttyp.Elem().Underlying()
	}
	if ttyp, ok := types.Unalias(typ).(interface {
		Elem() types.Type
	}); ok {
		if _, ok := ttyp.(*types.Pointer); !ok {
			typ = ttyp.Elem()
		}
	}

	return validEncodingBinaryType(pass, pos, typ)
}

func validEncodingBinaryType(pass *analysis.Pass, pos token.Pos, typ types.Type) bool {
	typ = typ.Underlying()
	switch typ := typ.(type) {
	case *types.Basic:
		switch typ.Kind() {
		case types.Uint8, types.Uint16, types.Uint32, types.Uint64,
			types.Int8, types.Int16, types.Int32, types.Int64,
			types.Float32, types.Float64, types.Complex64, types.Complex128, types.Invalid:
			return true
		case types.Bool:
			return version.Compare(check.StdlibVersion(pass, pos), "go1.8") >= 0
		}
		return false
	case *types.Struct:
		n := typ.NumFields()
		for i := range n {
			if !validEncodingBinaryType(pass, pos, typ.Field(i).Type()) {
				return false
			}
		}
		return true
	case *types.Array:
		return validEncodingBinaryType(pass, pos, typ.Elem())
	case *types.Interface:
		return true
	}
	return false
}
