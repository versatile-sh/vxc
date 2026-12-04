package shapes

import (
	"sync"
	"unsafe"
)

type big struct{ a, b, c int }

type small struct{ p *int }

type onePtr [1]*int

type fn func()

type alias = []int

type gen[T any] struct{ v T }

var pool sync.Pool

func shapes(i int, s string, p *int, b []byte, st big, sm small, m map[int]int, c chan int, f fn, up unsafe.Pointer, x any, e error, a alias, op onePtr) {
	pool.Put(i)
	pool.Put(s)
	pool.Put(p)
	pool.Put(b)
	pool.Put(st)
	pool.Put(&st)
	pool.Put(sm)
	pool.Put(m)
	pool.Put(c)
	pool.Put(f)
	pool.Put(up)
	pool.Put(x)
	pool.Put(e)
	pool.Put(a)
	pool.Put(op)
	pool.Put(1)
	pool.Put(nil)
	pool.Put(gen[int]{})
	pool.Put(&gen[int]{})
	pool.Put([2]int{})
	pool.Put(struct{}{})
	pool.Put(struct{ a *int }{})
	var q sync.Pool
	q.Put(i)
	defer pool.Put(i)
	go pool.Put(i)
	func() {
		pool.Put(i)
	}()
	h := pool.Put
	h(i)
}

func generic[T any, P ~*int, S ~[]int](t T, p P, s S, v *T) {
	pool.Put(t)
	pool.Put(p)
	pool.Put(s)
	pool.Put(v)
}
