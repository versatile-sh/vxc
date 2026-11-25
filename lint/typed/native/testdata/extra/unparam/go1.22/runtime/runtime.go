package runtime

import (
	"os"
	"sync/atomic"

	"example.com/runtime/dep"
)

type target struct{}

func fatal() {
	panic("fatal")
}

func (target) neverTarget(x int) int { return x + 1 }

type never struct{}

func (never) use() {
	g := target.neverTarget
	g(target{}, 1)
}

func (target) liveTarget(x int) int { return x + 1 }

type live struct{}

func (live) use() {
	g := target.liveTarget
	g(target{}, 1)
}

func (target) deadTarget(x int) int { return x + 1 }

type dead struct{}

func (dead) use() {
	g := target.deadTarget
	g(target{}, 1)
}

func (target) deadExitTarget(x int) int { return x + 1 }

type deadExit struct{}

func (deadExit) use() {
	g := target.deadExitTarget
	g(target{}, 1)
}

func (target) deadOwnTarget(x int) int { return x + 1 }

type deadOwn struct{}

func (deadOwn) use() {
	g := target.deadOwnTarget
	g(target{}, 1)
}

func (target) embeddedTarget(x int) int { return x + 1 }

type embedded struct{}

func (embedded) use() {
	g := target.embeddedTarget
	g(target{}, 1)
}

func (target) viaArgTarget(x int) int { return x + 1 }

type viaArg struct{}

func (viaArg) use() {
	g := target.viaArgTarget
	g(target{}, 1)
}

func (target) viaAtomicTarget(x int) int { return x + 1 }

type viaAtomic struct{}

func (viaAtomic) use() {
	g := target.viaAtomicTarget
	g(target{}, 1)
}

func (target) viaSigTarget(x int) int { return x + 1 }

type viaSig struct{}

func (viaSig) use() {
	g := target.viaSigTarget
	g(target{}, 1)
}

func (target) viaMapTarget(x int) int { return x + 1 }

type viaMap struct{}

func (viaMap) use() {
	g := target.viaMapTarget
	g(target{}, 1)
}

func (target) viaFuncTarget(x int) int { return x + 1 }

type viaFunc struct{}

func (viaFunc) use() {
	g := target.viaFuncTarget
	g(target{}, 1)
}

func (target) viaChanTarget(x int) int { return x + 1 }

type viaChan struct{}

func (viaChan) use() {
	g := target.viaChanTarget
	g(target{}, 1)
}

func (target) viaSliceTarget(x int) int { return x + 1 }

type viaSlice struct{}

func (viaSlice) use() {
	g := target.viaSliceTarget
	g(target{}, 1)
}

func (target) viaArrayTarget(x int) int { return x + 1 }

type viaArray struct{}

func (viaArray) use() {
	g := target.viaArrayTarget
	g(target{}, 1)
}

func (target) viaPtrTarget(x int) int { return x + 1 }

type viaPtr struct{}

func (viaPtr) use() {
	g := target.viaPtrTarget
	g(target{}, 1)
}

func (target) promotedTarget(x int) int { return x + 1 }

type promoted struct{ dep.Embed }

func (promoted) use() {
	g := target.promotedTarget
	g(target{}, 1)
}

func (target) exportedEmbedTarget(x int) int { return x + 1 }

type exportedEmbed struct{}

func (exportedEmbed) use() {
	g := target.exportedEmbedTarget
	g(target{}, 1)
}

func (target) unusedCallTarget(x int) int { return x + 1 }

type unusedCall struct{}

func (unusedCall) use() {
	g := target.unusedCallTarget
	g(target{}, 1)
}

func (target) genericTarget(x int) int { return x + 1 }

type generic[T any] struct{}

func (generic[T]) use() {
	g := target.genericTarget
	g(target{}, 1)
}

func (target) viaIfaceTarget(x int) int { return x + 1 }

type viaIface struct{}

func (viaIface) use() {
	g := target.viaIfaceTarget
	g(target{}, 1)
}

func (target) viaAliasTarget(x int) int { return x + 1 }

type viaAlias struct{}

func (viaAlias) use() {
	g := target.viaAliasTarget
	g(target{}, 1)
}

func (target) viaTupleTarget(x int) int { return x + 1 }

type viaTuple struct{}

func (viaTuple) use() {
	g := target.viaTupleTarget
	g(target{}, 1)
}

type holder struct{}

func (holder) Get() viaSig { return viaSig{} }

type ExportedOuter struct{ exportedEmbed }

type iface interface{ get() viaIface }

type alias = viaAlias

func pair() (viaTuple, int) { return viaTuple{}, 0 }

var sink any = live{}

func a() {
	panic("x")
	dep.Take(dead{})
}

func b() {
	os.Exit(1)
	dep.Take(deadExit{})
}

func c() {
	fatal()
	dep.Take(deadOwn{})
}

func d() {
	dep.Take(struct{ embedded }{})
	dep.Take(dep.Box[viaArg]{})
	dep.Take(&atomic.Pointer[viaAtomic]{})
	dep.Take(holder{})
	dep.Take(map[string]viaMap{})
	dep.Take(func(viaFunc) {})
	dep.Take(make(chan viaChan))
	dep.Take([]viaSlice{})
	dep.Take([1]viaArray{})
	dep.Take(&viaPtr{})
	dep.Take(promoted{})
	unusedCall{}.use()
	dep.Take(generic[int]{})
	dep.Take(func() iface { return nil })
	dep.Take(alias{})
	dep.Take(pair)
}

func calls() {
	target{}.neverTarget(1)
	target{}.neverTarget(1)
	target{}.neverTarget(1)
	target{}.neverTarget(1)
	target{}.liveTarget(1)
	target{}.liveTarget(1)
	target{}.liveTarget(1)
	target{}.liveTarget(1)
	target{}.deadTarget(1)
	target{}.deadTarget(1)
	target{}.deadTarget(1)
	target{}.deadTarget(1)
	target{}.deadExitTarget(1)
	target{}.deadExitTarget(1)
	target{}.deadExitTarget(1)
	target{}.deadExitTarget(1)
	target{}.deadOwnTarget(1)
	target{}.deadOwnTarget(1)
	target{}.deadOwnTarget(1)
	target{}.deadOwnTarget(1)
	target{}.embeddedTarget(1)
	target{}.embeddedTarget(1)
	target{}.embeddedTarget(1)
	target{}.embeddedTarget(1)
	target{}.viaArgTarget(1)
	target{}.viaArgTarget(1)
	target{}.viaArgTarget(1)
	target{}.viaArgTarget(1)
	target{}.viaAtomicTarget(1)
	target{}.viaAtomicTarget(1)
	target{}.viaAtomicTarget(1)
	target{}.viaAtomicTarget(1)
	target{}.viaSigTarget(1)
	target{}.viaSigTarget(1)
	target{}.viaSigTarget(1)
	target{}.viaSigTarget(1)
	target{}.viaMapTarget(1)
	target{}.viaMapTarget(1)
	target{}.viaMapTarget(1)
	target{}.viaMapTarget(1)
	target{}.viaFuncTarget(1)
	target{}.viaFuncTarget(1)
	target{}.viaFuncTarget(1)
	target{}.viaFuncTarget(1)
	target{}.viaChanTarget(1)
	target{}.viaChanTarget(1)
	target{}.viaChanTarget(1)
	target{}.viaChanTarget(1)
	target{}.viaSliceTarget(1)
	target{}.viaSliceTarget(1)
	target{}.viaSliceTarget(1)
	target{}.viaSliceTarget(1)
	target{}.viaArrayTarget(1)
	target{}.viaArrayTarget(1)
	target{}.viaArrayTarget(1)
	target{}.viaArrayTarget(1)
	target{}.viaPtrTarget(1)
	target{}.viaPtrTarget(1)
	target{}.viaPtrTarget(1)
	target{}.viaPtrTarget(1)
	target{}.promotedTarget(1)
	target{}.promotedTarget(1)
	target{}.promotedTarget(1)
	target{}.promotedTarget(1)
	target{}.exportedEmbedTarget(1)
	target{}.exportedEmbedTarget(1)
	target{}.exportedEmbedTarget(1)
	target{}.exportedEmbedTarget(1)
	target{}.unusedCallTarget(1)
	target{}.unusedCallTarget(1)
	target{}.unusedCallTarget(1)
	target{}.unusedCallTarget(1)
	target{}.genericTarget(1)
	target{}.genericTarget(1)
	target{}.genericTarget(1)
	target{}.genericTarget(1)
	target{}.viaIfaceTarget(1)
	target{}.viaIfaceTarget(1)
	target{}.viaIfaceTarget(1)
	target{}.viaIfaceTarget(1)
	target{}.viaAliasTarget(1)
	target{}.viaAliasTarget(1)
	target{}.viaAliasTarget(1)
	target{}.viaAliasTarget(1)
	target{}.viaTupleTarget(1)
	target{}.viaTupleTarget(1)
	target{}.viaTupleTarget(1)
	target{}.viaTupleTarget(1)
}
