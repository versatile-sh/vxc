package use

import (
	"example.com/lib"
	renamed "example.com/lib"
	"example.com/old"
	_ "example.com/old"
	again "example.com/old"
)

var beforeAnyFunction = lib.V1

func selectors(t lib.T, pt *lib.T, i lib.I) {
	lib.Old()
	lib.Fine()
	lib.Old2()
	lib.Mid()
	lib.Newline()
	lib.Wrapped()
	lib.Block()
	lib.NoSpace()
	lib.Lower()
	lib.Upper()
	renamed.Old()
	(lib.Old)()
	f := lib.Old
	f()
	_ = t.F
	_ = t.A
	_ = t.B
	_ = t.G
	_ = t.Inner.N
	_ = t.E
	_ = t.X
	_ = t.E.X
	_ = t.Kept
	t.F = 1
	t.F++
	_ = &t.F
	_ = pt.F
	_ = (*pt).F
	t.M()
	pt.M()
	t.P()
	pt.DP()
	t.DP()
	_ = t.M
	_ = lib.T.M
	_ = (*lib.T).DP
	_ = (*lib.T).P
	i.Old()
	i.New()
	i.JM()
	_ = lib.I.Old
	_ = lib.V1 + lib.V2 + lib.V3 + lib.V4
	_ = lib.W1 + lib.W2
	_ = lib.C1 + lib.C2 + lib.C3 + lib.C4
	var _ lib.G1
	var _ lib.G2
	var _ lib.Alias
	var _ lib.E
	var _ lib.Slice
	_ = lib.Slice{{S: 1}}[0].S
	_ = lib.Anon.Q
	_ = lib.New().Hidden
	lib.AfterEmptyGroup()
	lib.FirstOfNextFile()
	lib.SecondOfNextFile()
	old.F()
	old.G()
	again.F()
	var _ old.T
	switch t.Kept {
	case lib.C4:
	case lib.C3:
	}
}

func literals() {
	_ = lib.T{F: 1, A: 2, Kept: 3}
	_ = &lib.T{F: 1}
	_ = lib.T{}
	_ = lib.T{1, 2, 3, 4, struct{ N int }{}, lib.E{}, 5}
	_ = []lib.T{{F: 1}}
	_ = map[string]lib.T{"a": {F: 1}, "b": {F: 2}}
	_ = [...]lib.T{0: {F: 1}}
	_ = lib.T{Inner: struct{ N int }{N: 1}}
	_ = lib.T{E: lib.E{X: 1}}
	_ = renamed.T{B: 1}
	_ = old.T{F: 1}
	_ = lib.Generic[int]{Value: 1, Count: 2}
	_ = lib.Generic[lib.T]{Value: lib.T{F: 1}}
	_ = struct{ lib.T }{T: lib.T{A: 1}}
	_ = map[int]int{lib.V1: lib.V2}
	_ = []int{lib.C4: 1}
}

type alias = lib.T

type defined lib.T

type embeds struct{ lib.T }

type pointer struct{ *lib.T }

type generic[V any] struct{ lib.Generic[V] }

func local(a alias, d defined, e embeds, p pointer, g generic[int]) {
	_ = alias{F: 1}
	_ = defined{F: 1}
	_ = embeds{T: lib.T{F: 1}}
	_ = a.F
	_ = d.F
	_ = e.F
	_ = e.T.F
	_ = p.F
	a.M()
	e.M()
	e.DP()
	p.M()
	_ = g.Count
	_ = g.Value
	_ = g.Get()
	_ = e.Kept
}

func generics(g lib.Generic[int], pg *lib.Generic[string]) {
	_ = g.Value
	_ = g.Count
	_ = pg.Value
	_ = pg.Count
	_ = g.Get()
	g.Set(1)
	_ = pg.Get
	_ = lib.Generic[int].Get
	lib.GenericFunc(1)
	lib.GenericFunc[int](1)
	_ = lib.GenericFunc[string]
}

func closures() func() {
	return func() {
		lib.Old()
		go lib.Old()
		defer lib.Old()
	}
}
