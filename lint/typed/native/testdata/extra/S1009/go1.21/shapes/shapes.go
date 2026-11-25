package shapes

const zero = 0

const one = 1

type T struct{ xs []int }

func get() []int { return nil }

func checks[S ~[]int, M ~map[int]int | ~[]int, P ~[]int | ~*[3]int](xs []int, m map[int]int, ch chan int, p *[3]int, t T, s S, gm M, gp P) {
	_ = xs == nil || len(xs) == 0
	_ = xs != nil && len(xs) > 0
	_ = xs != nil && len(xs) != 0
	_ = xs != nil && len(xs) >= 1
	_ = xs != nil && len(xs) == 1
	_ = xs == nil || len(xs) <= 0
	_ = xs == nil || len(xs) < 1
	_ = xs == nil || len(xs) < 0
	_ = xs == nil || len(xs) == zero
	_ = xs != nil && len(xs) > zero
	_ = xs != nil && len(xs) != one
	_ = xs == nil || len(xs) == 0x0
	_ = xs == nil || len(xs) == 0.0
	_ = xs == nil || len(xs) == -0
	_ = (xs) == (nil) || (len((xs)) == (0))
	_ = nil == xs || len(xs) == 0
	_ = xs == nil && len(xs) == 0
	_ = xs != nil || len(xs) == 0
	_ = m == nil || len(m) == 0
	_ = ch != nil && len(ch) > 0
	_ = p != nil && len(p) > 0
	_ = t.xs == nil || len(t.xs) == 0
	_ = get() == nil || len(get()) == 0
	_ = s == nil || len(s) == 0
	_ = gm == nil || len(gm) == 0
	_ = gp == nil || len(gp) == 0
	_ = xs == nil || len(m) == 0
	_ = xs == nil || len(xs) == 0 || true
	_ = true && xs != nil && len(xs) > 0
}

func shadow(xs []int) {
	len := func([]int) int { return 0 }
	_ = xs == nil || len(xs) == 0
}
