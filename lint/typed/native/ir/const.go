package ir

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"

	"github.com/versatile-sh/vxc/lint/typed/native/ir/internal/typesinternal"
	"golang.org/x/exp/typeparams"
)

func soleTypeKind(typ types.Type) types.BasicInfo {
	state := types.IsBoolean | types.IsInteger | types.IsString
	underIs(typ, func(ut types.Type) bool {
		var c types.BasicInfo
		if t, ok := ut.(*types.Basic); ok {
			c = t.Info()
		}
		if c&types.IsNumeric != 0 {
			c = types.IsInteger
		}
		state = state & c
		return state != 0
	})
	return state
}

// NewConst returns a new constant of the specified value and type. val must be valid according to the specification of
// Const.Value.
func NewConst(val constant.Value, typ types.Type, source ast.Node) *Const {
	if val == nil {
		switch soleTypeKind(typ) {
		case types.IsBoolean:
			val = constant.MakeBool(false)
		case types.IsInteger:
			val = constant.MakeInt64(0)
		case types.IsString:
			val = constant.MakeString("")
		}
	}
	c := &Const{
		typ:   typ,
		Value: val,
	}
	c.setSource(source)
	return c
}

func intConst(i int64, source ast.Node) *Const {
	return NewConst(constant.MakeInt64(i), tInt, source)
}

func nilConst(typ types.Type, source ast.Node) *Const {
	return NewConst(nil, typ, source)
}

func stringConst(s string, source ast.Node) *Const {
	return NewConst(constant.MakeString(s), tString, source)
}

func zeroConst(t types.Type, source ast.Node) Constant {
	return NewConst(nil, t, source)
}

// RelString renders a Const with package names relative to from.
func (c *Const) RelString(from *types.Package) string {
	var p string
	if c.Value == nil {
		switch c.typ.(type) {
		case *types.Array, *types.Struct:
			p = "{}"
		case *types.Alias:
			switch c.typ.Underlying().(type) {
			case *types.Array, *types.Struct:
				p = "{}"
			default:
				p, _ = typesinternal.ZeroString(types.Unalias(c.typ), types.RelativeTo(from))
			}
		default:
			p, _ = typesinternal.ZeroString(c.typ, types.RelativeTo(from))
		}
	} else if c.Value.Kind() == constant.String {
		v := constant.StringVal(c.Value)
		const max = 20
		if len(v) > max {
			v = v[:max-3] + "..."
		}
		p = strconv.Quote(v)
	} else {
		p = c.Value.String()
	}
	return p + ":" + relType(c.Type(), from)
}

// Name returns the name of a Const.
func (c *Const) Name() string {
	return c.RelString(nil)
}

// String renders a Const as text, as WriteFunction prints it.
func (c *Const) String() string {
	return c.RelString(nil)
}

// Type returns the type of a Const.
func (c *Const) Type() types.Type {
	return c.typ
}

// Referrers returns the instructions that refer to a Const, or nil when it does not track them.
func (c *Const) Referrers() *[]Instruction {
	return nil
}

// Parent returns the function that holds a Const, or nil.
func (c *Const) Parent() *Function { return nil }

// RelString renders an AggregateConst with package names relative to from.
func (v *AggregateConst) RelString(pkg *types.Package) string {
	var b bytes.Buffer
	fmt.Fprint(&b, "const {")
	for i, vv := range v.Values {
		if i > 0 {
			fmt.Fprint(&b, ", ")
		}
		fmt.Fprint(&b, relName(vv, v))
	}
	fmt.Fprint(&b, "}")
	return b.String()
}

// Name returns the name of an AggregateConst.
func (v *AggregateConst) Name() string {
	return v.RelString(nil)
}

// String renders an AggregateConst as text, as WriteFunction prints it.
func (v *AggregateConst) String() string {
	return v.RelString(nil)
}

// Type returns the type of an AggregateConst.
func (v *AggregateConst) Type() types.Type {
	return v.typ
}

// Referrers returns the instructions that refer to an AggregateConst, or nil when it does not track them.
func (v *AggregateConst) Referrers() *[]Instruction {
	return nil
}

// Parent returns the function that holds an AggregateConst, or nil.
func (v *AggregateConst) Parent() *Function { return nil }

// IsNil returns true if this constant represents a typed or untyped nil value.
func (c *Const) IsNil() bool {
	return c.Value == nil && nillable(c.typ)
}

func nillable(t types.Type) bool {
	if typeparams.IsTypeParam(t) {
		return underIs(t, func(u types.Type) bool {
			return u != nil && nillable(u)
		})
	}
	switch t := t.Underlying().(type) {
	case *types.Basic:
		return t.Kind() == types.UnsafePointer
	case *types.Pointer, *types.Slice, *types.Chan, *types.Map, *types.Signature:
		return true
	case *types.Interface:
		return true
	default:
		return false
	}
}

// Int64 returns the numeric value of this constant truncated to fit a signed 64-bit integer.
func (c *Const) Int64() int64 {
	switch x := constant.ToInt(c.Value); x.Kind() {
	case constant.Int:
		if i, ok := constant.Int64Val(x); ok {
			return i
		}
		return 0
	case constant.Float:
		f, _ := constant.Float64Val(x)
		return int64(f)
	}
	panic(fmt.Sprintf("unexpected constant value: %T", c.Value))
}

// Uint64 returns the numeric value of this constant truncated to fit an unsigned 64-bit integer.
func (c *Const) Uint64() uint64 {
	switch x := constant.ToInt(c.Value); x.Kind() {
	case constant.Int:
		if u, ok := constant.Uint64Val(x); ok {
			return u
		}
		return 0
	case constant.Float:
		f, _ := constant.Float64Val(x)
		return uint64(f)
	}
	panic(fmt.Sprintf("unexpected constant value: %T", c.Value))
}

// Float64 returns the numeric value of this constant truncated to fit a float64.
func (c *Const) Float64() float64 {
	x := constant.ToFloat(c.Value)
	f, _ := constant.Float64Val(x)
	return f
}

// Complex128 returns the complex value of this constant truncated to fit a complex128.
func (c *Const) Complex128() complex128 {
	x := constant.ToComplex(c.Value)
	re, _ := constant.Float64Val(constant.Real(x))
	im, _ := constant.Float64Val(constant.Imag(x))
	return complex(re, im)
}
