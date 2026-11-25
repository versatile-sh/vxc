package shapes

func f() bool { return true }

type T struct{ a, b int }

func chains(a, b bool, x int, s []int, m map[string]int, ch chan int, t T, p *T) {
	if a {
	} else if a {
	}
	if a {
	} else if b {
	} else if a {
	} else if a {
	}
	if a {
	} else if a {
	}
	if x > 0 {
	} else if x > 0 {
	} else if x < 0 {
	}
	if y := x; y > 0 {
	} else if a {
	} else if a {
	}
	if a {
	} else if f() {
	} else if b {
	} else if b {
	}
	if a {
	} else if y := x; y > 0 {
	} else if b {
	} else if b {
	}
	if a {
	} else {
		if a {
		} else if a {
		}
	}
	if s[0] == 1 {
	} else if s[0] == 1 {
	}
	if m["k"] == 1 {
	} else if m["k"] == 1 {
	}
	if <-ch == 1 {
	} else if <-ch == 1 {
	}
	if t == (T{1, 2}) {
	} else if t == (T{1, 2}) {
	}
	if &x == nil {
	} else if &x == nil {
	}
	if p.a == 1 &&
		p.b == 2 {
	} else if p.a == 1 && p.b == 2 {
	}
	if func() bool { return a } == nil {
	} else if func() bool { return a } == nil {
	}
	if int(x) > 0 {
	} else if int(x) > 0 {
	}
	if (a) && b {
	} else if a && b {
	}
	if a /* one */ {
	} else if a /* two */ {
	}
	if a {
	} else if b {
	}
	if a {
	}
	if s[1:2] == nil {
	} else if s[1:2] == nil {
	}
	if any(x).(int) > 0 {
	} else if any(x).(int) > 0 {
	}
}

func generic[T comparable](a, b T) {
	if a == b {
	} else if a == b {
	}
}
