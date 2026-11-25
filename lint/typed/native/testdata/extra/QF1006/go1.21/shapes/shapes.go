package shapes

func f() bool { return true }

func loops(a, b int, c bool, xs []int) {
	for {
		if c {
			break
		}
		a++
	}
	for {
		if a == b {
			break
		}
	}
	for {
		if a < b || c {
			break
		}
	}
	for {
		if !(a < b && c) {
			break
		}
	}
	for {
		if !c {
			break
		}
	}
	for {
		if f() {
			break
		}
	}
	for {
		if c {
			break
		} else {
		}
	}
	for {
		if c {
			break
		} else {
			a++
		}
	}
	for {
		if ok := f(); ok {
			break
		}
	}
	for {
		if c {
			{
				break
			}
		}
	}
	for {
		{
			if c {
				break
			}
		}
		a++
	}
	for {
		if c {
			continue
		}
		break
	}
	for {
		if c {
			a++
			break
		}
	}
	for {
		a++
		if c {
			break
		}
	}
	for a < b {
		if c {
			break
		}
	}
	for i := 0; ; i++ {
		if c {
			break
		}
	}
	for range xs {
		if c {
			break
		}
	}
outer:
	for {
		for {
			if c {
				break outer
			}
		}
	}
	for {
		if c { // trailing
			break
		}
	}
	for {
		if (struct{ x int }{a}).x > 0 {
			break
		}
	}
}
