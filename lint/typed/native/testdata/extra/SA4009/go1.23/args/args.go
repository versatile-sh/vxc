package args

func plain(a, b int) int {
	a = 1
	return a + b
}

func generic[T any](v T, w T) T {
	v = w
	return v
}

func use() { _ = generic(1, 2) }

func closure(x int) func(int) int {
	return func(y int) int {
		y = 2
		x = 3
		return y + x
	}
}

func outerShape(p int) {
	f := func(p int) {
		p = 2
		_ = p
	}
	f(p)
}

func shadow(n int) int {
	{
		n := 4
		n = 5
		_ = n
	}
	n = 6
	return n
}

func multi(a, b string) (string, string) {
	a, b = b, a
	return a, b
}

func unused(a int) {
	if false {
		a = 1
		_ = a
	}
}

type R struct{ n int }

func (r R) set(n int) R {
	n = 7
	r.n = n
	return r
}

func variadic(xs ...int) int {
	xs = nil
	return len(xs)
}
