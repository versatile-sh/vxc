package shapes

type channel chan int

type alias = chan string

type slice []int

type table map[string]int

const zero = 0

func channels(n int) {
	_ = make(chan int, 0)
	_ = make(chan int)
	_ = make(chan int, 1)
	_ = make(chan<- int, 0)
	_ = make(<-chan int, 0)
	_ = make(channel, 0)
	_ = make(alias, 0)
	_ = make((chan int), (0))
	_ = (make)(chan int, 0)
	_ = make(chan int, -0)
	_ = make(chan int, +0)
	_ = make(chan int, - -0)
	_ = make(chan int, 00)
	_ = make(chan int, 0x0)
	_ = make(chan int, 0b0)
	_ = make(chan int, 0_0)
	_ = make(chan int, zero)
	_ = make(chan int, 0+0)
	_ = make(chan int, n)
	_ = make(chan int, int(0))
	_ = make(chan int, 0.0)
	_ = make(chan int, '\x00')
	_ = make(chan chan int, 0)
	_ = make(chan struct {
		a int
	}, 0)
	_ = make([]int, 0)
	_ = make(slice, 0)
	_ = make(map[string]int, 0)
	_ = make(table, 0)
}

func slices(n, m int, xs []int, s struct{ n int }, f func() int, ch chan int) {
	_ = make([]int, 0, 0)
	_ = make([]int, n, n)
	_ = make([]int, (n), n)
	_ = make([]int, n, (n))
	_ = make([]int, n, m)
	_ = make([]int, 0, n)
	_ = make(slice, 1, 1)
	_ = make(slice, 1, 01)
	_ = make(slice, 1, 1.0)
	_ = make([]int, len(xs), len(xs))
	_ = make([]int, len(xs), cap(xs))
	_ = make([]int, len(xs), len((xs)))
	_ = make([]int, s.n, s.n)
	_ = make([]int, s.n, (s).n)
	_ = make([]int, n+m, n+m)
	_ = make([]int, n+m, m+n)
	_ = make([]int, n+m, (n)+(m))
	_ = make([]int, n*2, n*2)
	_ = make([]int, -n, -n)
	_ = make([]int, xs[0], xs[0])
	_ = make([]int, xs[n:][0], xs[n:][0])
	_ = make([]int, f(), f())
	_ = make([]int, <-ch, <-ch)
	_ = make([]int, int(n), int(n))
	_ = make([]int, int(n), int64(n))
	_ = make([]int, func() int { return n }(), func() int { return n }())
	_ = make([]int, func() int { return n }(), func() int { return m }())
	_ = make([]int, func() int {
		{
			return n
		}
	}(), func() int { return n }())
	_ = make([]int, func() int {
		// a comment
		return n
	}(), func() int { return n }())
	_ = make([]int, []int{1, 2}[0], []int{1, 2}[0])
	_ = make([]int, []int{1, 2}[0], []int{1, 3}[0])
	_ = make([]int, struct{ a int }{1}.a, struct{ a int }{1}.a)
	_ = make([]int, struct{ a int }{1}.a, struct{ b int }{1}.b)
	_ = make([]int, xs[1:2:3][0], xs[1:2:3][0])
	_ = make([]int, xs[1:2:3][0], xs[1:2][0])
	_ = make([]int, interface{}(n).(int), interface{}(n).(int))
	_ = make([]int, *&n, *&n)
	_ = make([]int, 'a', 'a')
	_ = make([]int, 'a', 97)
}

func shadowed(n int) {
	make := func(interface{}, ...int) int { return 0 }
	_ = make(nil, n, n)
	_ = make(nil, 0)
}

func generic[C chan int, D ~chan int, E chan int | chan<- int, S ~[]int, M ~map[string]int](n int) {
	_ = make(C, 0)
	_ = make(D, 0)
	_ = make(E, 0)
	_ = make(S, 0)
	_ = make(M, 0)
	_ = make(S, n, n)
}
