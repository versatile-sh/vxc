package loops

func old(n int) []func() int {
	var fs []func() int
	for i := 0; i < n; i++ {
		v := i
		v = i * 2
		_ = v
		fs = append(fs, func() int { return i })
	}
	x := 0
	_ = x
	for i := 0; i < n; i++ {
		x = i
	}
	x = 1
	return fs
}

func reassignInsideLoop2() {
	var x int = 0
	var y int = 1
	for i := 1; i < 3; i++ {
		x += y
		y *= 2 * i
	}
	println(x)
}
