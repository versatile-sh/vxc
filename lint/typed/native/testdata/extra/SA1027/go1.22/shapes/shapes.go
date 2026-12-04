package shapes

import "sync/atomic"

type t struct {
	a int32
	b int64
	c int64
	d [3]int32
	e int64
	s struct {
		x int32
		y uint64
	}
}

type outer struct {
	t
	z uint64
}

var global t

func shapes(p *t, o *outer) {
	atomic.AddInt64(&p.b, 1)
	atomic.AddUint64(&p.s.y, 1)
	atomic.LoadInt64(&p.e)
	atomic.StoreInt64(&global.c, 1)
	atomic.SwapUint64(&o.z, 1)
	atomic.CompareAndSwapInt64(&o.b, 1, 2)
	atomic.AddInt64(&o.t.e, 1)
	defer atomic.AddInt64(&p.e, 1)
	go atomic.LoadUint64(&o.z)
	func() {
		atomic.AddInt64(&p.e, 1)
	}()
	var x int64
	atomic.AddInt64(&x, 1)
}
