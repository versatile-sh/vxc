package shapes

func get() int { return 1 }

func decls(c bool, y int) {
	var a int
	a = 1
	var b int
	b = b + 1
	var d int
	d = 1
	d = 2
	var e, f int
	e = 1
	var g int = 0
	g = 1
	var (
		h int
	)
	h = get()
	var i int
	y = 1
	i = 2
	var j int
	j, y = 1, 2
	var k int
	(k) = 1
	var l int
	l += 1
	var m int
	{
		m = 1
	}
	var n int
	n = 1
	if c {
		n = 3
	}
	var o int
	o = 1
	fn := func() { o = 2 }
	var p int
	p = func() int { return p }()
	var q interface{}
	q = get()
	var r []int
	r = []int{1, 2}
	var s func() int
	s = func() int { return 0 }
	var t, u = 1, 2
	t = 3
	const v = 1
	var w int
	w = v
	_, _, _, _, _, _, _, _, _, _, _, _ = a, b, d, e, f, g, h, i, j, k, l, m
	_, _, _, _, _, _, _, _, _, _ = n, o, fn, p, q, r, s, t, u, w
}

func cases(x int) {
	switch x {
	case 1:
		var a int
		a = 1
		_ = a
	}
	go func() {
		var b int
		b = 2
		_ = b
	}()
	var c int
	c = 1
	_ = c
}

func last() int {
	var a int
	return a
}
