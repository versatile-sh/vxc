package shapes

func negations(b, c bool, x int, f func() bool) {
	_ = !!b
	_ = !(!b)
	_ = !(!(b))
	_ = !!!b
	_ = !!!!b
	_ = !(!b && c)
	_ = !!(b && c)
	_ = !!f()
	_ = -(-x)
	_ = ^^x
	_ = !b
	_ = !!b
	if !!b {
		return
	}
}
