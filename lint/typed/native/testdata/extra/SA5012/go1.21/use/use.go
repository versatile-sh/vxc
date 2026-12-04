package use

import (
	"strings"

	"example.com/lib"
)

func local(kv ...int) {
	if len(kv)%2 != 0 {
		panic("odd")
	}
}

func calls(l lib.Logger, pl *lib.Logger) {
	lib.Pairs("a")
	lib.Pairs("a", "b")
	lib.PairsEq([]any{1, 2, 3})
	lib.Wrap("p", "a", "b", "c")
	lib.Deep("a")
	l.With(1, 2, 3)
	pl.Indirect(1)
	pl.With(1, 2)
	lib.Conditional([]string{"a"}, true)
	lib.Generic(1, 2, 3)
	lib.Generic[string]("a")
	lib.Closure()(1, 2, 3)
	local(1)
	local(1, 2)
	kv := []string{"a", "b", "c"}
	lib.Pairs(kv...)
	lib.Pairs(kv[1:]...)
	lib.Pairs(kv[:1]...)
	var arr [5]string
	lib.Pairs(arr[:]...)
	lib.Pairs(arr[1:4]...)
	strings.NewReplacer("a", "b", "c")
	f := func(kv ...int) {
		if len(kv)%2 != 0 {
			panic("odd")
		}
	}
	f(1, 2, 3)
	method := l.With
	method(1)
	(*lib.Logger).Indirect(pl, 1, 2, 3)
}
