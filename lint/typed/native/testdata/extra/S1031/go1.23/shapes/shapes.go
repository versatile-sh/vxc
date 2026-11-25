package shapes

type S []int

type T struct{ xs []int }

type ints []int

func loops[P ~[]int, R ints | []int](xs []int, m map[int]int, ch chan int, p *[3]int, f func(func(int) bool), s S, t T, gp P, gr R) {
	if xs != nil {
		for range xs {
		}
	}
	if (xs) != nil {
		for _, x := range xs {
			_ = x
		}
	}
	if m != nil {
		for k := range m {
			_ = k
		}
	}
	if ch != nil {
		for range ch {
		}
	}
	if p != nil {
		for range p {
		}
	}
	if f != nil {
		for range f {
		}
	}
	if s != nil {
		for range s {
		}
	}
	if t.xs != nil {
		for range t.xs {
		}
	}
	if xs != nil {
		for range xs {
		}
	} else {
	}
	if xs != nil {
		for range xs {
		}
	} else {
		_ = 1
	}
	if xs != nil {
	label:
		for range xs {
			break label
		}
	}
	if xs != nil {
		{
			for range xs {
			}
		}
	}
	if xs != nil {
		for range xs {
		}
		_ = 1
	}
	if nil != xs {
		for range xs {
		}
	}
	if ys := xs; ys != nil {
		for range ys {
		}
	}
	if xs != nil {
		for range m {
		}
	}
	if gp != nil {
		for range gp {
		}
	}
	if gr != nil {
		for range gr {
		}
	}
}

var global []int

func globals() {
	if global != nil {
		for range global {
		}
	}
}
