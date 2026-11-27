package knowledge

import (
	"go/token"
	"go/types"
	"sync"
)

var signatures = sync.OnceValue(func() map[string]*types.Signature {
	return map[string]*types.Signature{
		"(io.Seeker).Seek": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.Int64]),
				types.NewParam(token.NoPos, nil, "", types.Typ[types.Int]),
			),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.Int64]),
				types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
			),
			false,
		),

		"(io.Writer).Write": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
			),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.Int]),
				types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
			),
			false,
		),

		"(io.StringWriter).WriteString": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.String]),
			),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.Int]),
				types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
			),
			false,
		),

		"(encoding.TextMarshaler).MarshalText": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
				types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
			),
			false,
		),

		"(encoding/json.Marshaler).MarshalJSON": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.NewSlice(types.Typ[types.Byte])),
				types.NewParam(token.NoPos, nil, "", types.Universe.Lookup("error").Type()),
			),
			false,
		),

		"(fmt.Stringer).String": types.NewSignatureType(nil, nil, nil,
			types.NewTuple(),
			types.NewTuple(
				types.NewParam(token.NoPos, nil, "", types.Typ[types.String]),
			),
			false,
		),
	}
})

// Signatures returns the standard library method signatures, built on first use.
func Signatures() map[string]*types.Signature { return signatures() }

var interfaces = sync.OnceValue(func() map[string]*types.Interface {
	return map[string]*types.Interface{
		"fmt.Stringer": types.NewInterfaceType(
			[]*types.Func{
				types.NewFunc(token.NoPos, nil, "String", signatures()["(fmt.Stringer).String"]),
			},
			nil,
		).Complete(),

		"error": types.Universe.Lookup("error").Type().Underlying().(*types.Interface),

		"io.Writer": types.NewInterfaceType(
			[]*types.Func{
				types.NewFunc(token.NoPos, nil, "Write", signatures()["(io.Writer).Write"]),
			},
			nil,
		).Complete(),

		"io.StringWriter": types.NewInterfaceType(
			[]*types.Func{
				types.NewFunc(token.NoPos, nil, "WriteString", signatures()["(io.StringWriter).WriteString"]),
			},
			nil,
		).Complete(),

		"encoding.TextMarshaler": types.NewInterfaceType(
			[]*types.Func{
				types.NewFunc(token.NoPos, nil, "MarshalText", signatures()["(encoding.TextMarshaler).MarshalText"]),
			},
			nil,
		).Complete(),

		"encoding/json.Marshaler": types.NewInterfaceType(
			[]*types.Func{
				types.NewFunc(token.NoPos, nil, "MarshalJSON", signatures()["(encoding/json.Marshaler).MarshalJSON"]),
			},
			nil,
		).Complete(),
	}
})

// Interfaces returns the standard library interfaces, built on first use.
func Interfaces() map[string]*types.Interface { return interfaces() }
