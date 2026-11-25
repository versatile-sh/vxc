package shapes

type T struct{ a, b int }

func f() bool { return true }

func demorgan(a, b, c bool, x, y int, s []int, t T, fl float64, m map[int]bool) {
	_ = !(a && b)
	_ = !(a || b)
	_ = !(x == y)
	_ = !(x != y)
	_ = !(x < y)
	_ = !(x > y)
	_ = !(x <= y)
	_ = !(x >= y)
	_ = !(a && (b || c))
	_ = !(a && b && c)
	_ = !(a || b || c)
	_ = !(!a && b)
	_ = !((a || b) && c)
	_ = !(x == 1 && (y == 2 || x == 3))
	_ = !(fl > 1)
	_ = !(x == int(fl))
	_ = !(f() && a)
	_ = !(s[0] == x && t.a == y)
	_ = !(m[x] || m[y])
	_ = !(func() bool { return a }() && b)
	_ = !a
	_ = !(a)
	_ = c && !(a && b)
	_ = !(a && b) == c
	if !(a && b) {
	}
	for !(x < y && a) {
	}
	switch !(a || b) {
	}
	_ = []bool{!(a && b)}
	_ = !(T{1, 2} == t && a)
	_ = !(x == y &&
		a)
}
