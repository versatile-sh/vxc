package fin

import "runtime"

type T struct{ n int }

type G[E any] struct{ e E }

func direct() {
	x := &T{}
	runtime.SetFinalizer(x, func(*T) {
		println(x.n)
	})
}

func generic[E any]() {
	g := &G[E]{}
	runtime.SetFinalizer(g, func(*G[E]) {
		_ = g.e
	})
}

func use() { generic[int]() }

func other() {
	x := &T{}
	y := &T{}
	runtime.SetFinalizer(x, func(*T) {
		println(y.n)
	})
}

func value() {
	x := &T{}
	f := func(*T) { println(x.n) }
	runtime.SetFinalizer(x, f)
}

func nested() {
	go func() {
		x := &T{}
		runtime.SetFinalizer(x, func(t *T) {
			_ = x
		})
	}()
	defer runtime.SetFinalizer(new(T), nil)
}

func aliased() {
	set := runtime.SetFinalizer
	x := &T{}
	set(x, func(*T) { _ = x })
}

//line fin.y:3
func lined() {
	x := &T{}
	runtime.SetFinalizer(x, func(*T) { _ = x })
}
