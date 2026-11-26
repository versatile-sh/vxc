package irutil

import (
	"github.com/versatile-sh/vxc/lint/typed/native/ir"
)

// IsStub reports whether a function is a stub. A function is considered a stub if it has no instructions or if all it
// does is return a fixed value (either an actual constant or a new allocation).
func IsStub(fn *ir.Function) bool {
	if fn.Source() == nil {
		return false
	}

	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			switch instr.(type) {
			case *ir.Panic:
			case *ir.Return:
			case *ir.Jump:
			case *ir.MakeInterface:
			case *ir.Alloc:
			default:
				return false
			}
		}
	}
	return true
}

// IsTrivial reports whether a function is trivial. A function is considered trivial if it is a stub, only returns a
// global variable, or calls another trivial function.
func IsTrivial(fn *ir.Function) bool {
	return isTrivial(fn, nil)
}

func isTrivial(fn *ir.Function, seen map[*ir.Function]struct{}) bool {
	if fn == nil || fn.Source() == nil {
		return false
	}

	if _, ok := seen[fn]; ok {
		return false
	}

	for _, b := range fn.Blocks {
		for _, instr := range b.Instrs {
			switch instr := instr.(type) {
			case *ir.Panic:
			case *ir.Return:
			case *ir.Jump:
			case *ir.MakeInterface:
			case *ir.Alloc:
			case *ir.Load:
				if _, ok := instr.X.(*ir.Global); !ok {
					return false
				}
			case *ir.Call:
				if seen == nil {
					seen = make(map[*ir.Function]struct{})
				}
				seen[fn] = struct{}{}
				callee := instr.Call.StaticCallee()
				if callee == nil || !isTrivial(callee, seen) {
					return false
				}
			default:
				return false
			}
		}
	}
	return true
}
