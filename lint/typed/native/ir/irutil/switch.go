package irutil

import (
	"bytes"
	"fmt"
	"go/token"
	"go/types"

	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// A ConstCase represents a single constant comparison. It is part of a Switch.
type ConstCase struct {
	Block *ir.BasicBlock
	Body  *ir.BasicBlock
	Value *ir.Const
}

// A TypeCase represents a single type assertion. It is part of a Switch.
type TypeCase struct {
	Block   *ir.BasicBlock
	Body    *ir.BasicBlock
	Type    types.Type
	Binding ir.Value
}

// A Switch is a logical high-level control flow operation (a multiway branch) discovered by analysis of a CFG
// containing only if/else chains. It is not part of the ir.Instruction set.
type Switch struct {
	Start      *ir.BasicBlock
	X          ir.Value
	ConstCases []ConstCase
	TypeCases  []TypeCase
	Default    *ir.BasicBlock
}

// String renders a Switch as text, as WriteFunction prints it.
func (sw *Switch) String() string {
	var buf bytes.Buffer
	if sw.ConstCases != nil {
		fmt.Fprintf(&buf, "switch %s {\n", sw.X.Name())
		for _, c := range sw.ConstCases {
			fmt.Fprintf(&buf, "case %s: %s\n", c.Value.Name(), c.Body.Instrs[0])
		}
	} else {
		fmt.Fprintf(&buf, "switch %s.(type) {\n", sw.X.Name())
		for _, c := range sw.TypeCases {
			fmt.Fprintf(&buf, "case %s %s: %s\n",
				c.Binding.Name(), c.Type, c.Body.Instrs[0])
		}
	}
	if sw.Default != nil {
		fmt.Fprintf(&buf, "default: %s\n", sw.Default.Instrs[0])
	}
	fmt.Fprintf(&buf, "}")
	return buf.String()
}

// Switches examines the control-flow graph of fn and returns the set of inferred value and type switches. A value
// switch tests an ir.Value for equality against two or more compile-time constant values.
func Switches(fn *ir.Function) []Switch {
	var switches []Switch
	seen := make(map[*ir.BasicBlock]bool)
	for _, b := range fn.DomPreorder() {
		if x, k := isComparisonBlock(b); x != nil {
			sw := Switch{Start: b, X: x}
			valueSwitch(&sw, k, seen)
			if len(sw.ConstCases) > 1 {
				switches = append(switches, sw)
			}
		}

		if y, x, T := isTypeAssertBlock(b); y != nil {
			sw := Switch{Start: b, X: x}
			typeSwitch(&sw, y, T, seen)
			if len(sw.TypeCases) > 1 {
				switches = append(switches, sw)
			}
		}
	}
	return switches
}

func valueSwitch(sw *Switch, k *ir.Const, seen map[*ir.BasicBlock]bool) {
	b := sw.Start
	x := sw.X
	for sw.X == x {
		if seen[b] {
			break
		}
		seen[b] = true

		sw.ConstCases = append(sw.ConstCases, ConstCase{
			Block: b,
			Body:  b.Succs[0],
			Value: k,
		})
		b = b.Succs[1]
		n := 0
		for _, instr := range b.Instrs {
			switch instr.(type) {
			case *ir.If, *ir.BinOp:
				n++
			case *ir.Phi:
			default:
				n += 1000
			}
		}
		if n != 2 {
			break
		}
		if len(b.Preds) != 1 {
			break
		}
		x, k = isComparisonBlock(b)
	}
	sw.Default = b
}

func typeSwitch(sw *Switch, y ir.Value, T types.Type, seen map[*ir.BasicBlock]bool) {
	b := sw.Start
	x := sw.X
	for sw.X == x {
		if seen[b] {
			break
		}
		seen[b] = true

		sw.TypeCases = append(sw.TypeCases, TypeCase{
			Block:   b,
			Body:    b.Succs[0],
			Type:    T,
			Binding: y,
		})
		b = b.Succs[1]
		n := 0
		for _, instr := range b.Instrs {
			switch instr.(type) {
			case *ir.TypeAssert, *ir.Extract, *ir.If:
				n++
			case *ir.Phi:
			default:
				n += 1000
			}
		}
		if n != 4 {
			break
		}
		if len(b.Preds) != 1 {
			break
		}
		y, x, T = isTypeAssertBlock(b)
	}
	sw.Default = b
}

func isComparisonBlock(b *ir.BasicBlock) (v ir.Value, k *ir.Const) {
	if n := len(b.Instrs); n >= 2 {
		if i, ok := b.Instrs[n-1].(*ir.If); ok {
			if binop, ok := i.Cond.(*ir.BinOp); ok && binop.Block() == b && binop.Op == token.EQL {
				if k, ok := binop.Y.(*ir.Const); ok {
					return binop.X, k
				}
				if k, ok := binop.X.(*ir.Const); ok {
					return binop.Y, k
				}
			}
		}
	}
	return
}

func isTypeAssertBlock(b *ir.BasicBlock) (y, x ir.Value, T types.Type) {
	if n := len(b.Instrs); n >= 4 {
		if i, ok := b.Instrs[n-1].(*ir.If); ok {
			if ext1, ok := i.Cond.(*ir.Extract); ok && ext1.Block() == b && ext1.Index == 1 {
				if ta, ok := ext1.Tuple.(*ir.TypeAssert); ok && ta.Block() == b {
					if ext0, ok := b.Instrs[n-3].(*ir.Extract); ok {
						return ext0, ta.X, ta.AssertedType
					}
				}
			}
		}
	}
	return
}
