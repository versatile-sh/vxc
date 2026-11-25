package shapes

func assigns(a, b int, c bool) {
	x := false
	if a > b {
		x = true
	}
	y := true
	if a > b {
		y = false
	}
	z := (false)
	if a > b {
		z = (true)
	}
	w := false
	if a > b {
		w = false
	}
	v := false
	if c {
		v = true
	} else {
	}
	u := false
	if c {
		u = true
	} else {
		u = false
	}
	t := false
	if x := c; x {
		t = true
	}
	s := false
	if c {
		_ = s
	}
	r := false
label:
	if c {
		r = true
	}
	q := false
	if c {
		q = true
		_ = q
	}
	p := false
	if c {
		{
			p = true
		}
	}
	var o bool
	if c {
		o = true
	}
	n := false
	if c {
		x = true
	}
	m, l := false, true
	if c {
		m = true
	}
	k := false
	if c || a == b {
		k = true
	}
	_ = func() {
		j := true
		if c {
			j = false
		}
		_ = j
	}
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = x, y, z, w, v, u, t, r, q, p, o, n, m, l, k
	goto label
}

func shadowed(c bool) {
	true := false
	x := true
	if c {
		x = false
	}
	_ = x
}

func labelled(c bool) {
first:
	x := false
	if c {
		x = true
	}
	_ = x
	goto first
}
