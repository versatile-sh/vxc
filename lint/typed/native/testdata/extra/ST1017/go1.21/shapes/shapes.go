package shapes

const c = 1

type T int

func yoda(x int, s string, t T, f float64) {
	_ = 1 == x
	_ = 1 != x
	_ = (1) == (x)
	_ = 1+2 == x
	_ = -1 == x
	_ = "a" == s
	_ = 'a' == rune(x)
	_ = c == x
	_ = int(1) == x
	_ = 1 == c
	_ = 1 == 2
	_ = x == 1
	_ = 1 < x
	_ = 1.5 == f
	_ = 1 == T(x)
	_ = 2 == t
	_ = 1 == x+0
	_ = 1 == len(s)
	_ = (1 == x) == true
	_ = 1 ==
		x
	if 0 == x {
	}
}
