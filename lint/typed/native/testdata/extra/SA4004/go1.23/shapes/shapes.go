package shapes

import "iter"

func loops(xs []int, m map[int]int, ch chan int, s string, p *[3]int, a [2]int, seq iter.Seq[int]) int {
	for range xs {
		if len(xs) > 1 {
			continue
		}
		break
	}
	for _, x := range xs {
		if x > 1 {
			return x
		}
		return 0
	}
	for range m {
		if len(m) > 1 {
			break
		}
		return 1
	}
	for range ch {
		switch {
		case true:
		}
		break
	}
	for range s {
		select {
		default:
		}
		return 2
	}
	for range p {
		for range xs {
		}
		return 3
	}
	for range a {
		if true {
			goto end
		}
		return 4
	}
end:
	for range 10 {
		if true {
		}
		return 5
	}
	for range seq {
		if true {
		}
		return 6
	}
	for i := 0; i < 3; i++ {
		if i > 1 {
		}
		break
	}
	for {
		if true {
		}
		return 7
	}
}

func labels(xs []int) int {
outer:
	for range xs {
		for range xs {
			if true {
				continue outer
			}
			break outer
		}
		if true {
		}
		break outer
	}
inner:
	for range xs {
		for range xs {
			if true {
				continue inner
			}
			return 1
		}
		if true {
		}
		return 2
	}
	for range xs {
	other:
		for range xs {
			if true {
				continue other
			}
			break
		}
		if true {
		}
		return 3
	}
	return 0
}

func nested(xs []int) func() int {
	return func() int {
		for range xs {
			if true {
			}
			return 1
		}
		f := func() int {
			for range xs {
				if true {
				}
				return 2
			}
			return 0
		}
		return f()
	}
}

func generic[S ~[]E, A ~[3]E, P ~*[3]E, E any, M ~map[int]E, C ~chan E, T ~string, F ~func(func(int) bool)](s S, a A, p P, m M, c C, t T, f F) {
	for range s {
		if true {
		}
		break
	}
	for range a {
		if true {
		}
		break
	}
	for range p {
		if true {
		}
		break
	}
	for range m {
		if true {
		}
		break
	}
	for range c {
		if true {
		}
		break
	}
	for range t {
		if true {
		}
		break
	}
	for range f {
		if true {
		}
		break
	}
}

type ints []int

func union[S ints | []int](s S) {
	for range s {
		if true {
		}
		break
	}
}

var global = func(xs []int) {
	for range xs {
		if true {
		}
		break
	}
}
