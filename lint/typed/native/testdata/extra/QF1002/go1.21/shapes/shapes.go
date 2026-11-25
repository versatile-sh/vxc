package shapes

type T struct{ a int }

func f() int { return 0 }

func switches(x, y int, s []int, t T, p *T, ch chan int, fn func()) {
	switch {
	case x == 1:
	case x == 2, x == 3:
	default:
	}
	switch {
	case x == 1 || x == 2:
	case (x == 3):
	case (x == 4 || x == 5) || x == 6:
	}
	switch {
	case x == (1):
	case x == (2):
	}
	switch z := f(); {
	case z == 1:
	case z == 2:
	}
	switch _ = f(); {
	}
	switch {
	case x == 1:
	case y == 2:
	}
	switch {
	case f() == 1:
	}
	switch {
	case x == f():
	}
	switch {
	case x == 1 && y == 2:
	}
	switch {
	case x != 1:
	}
	switch {
	default:
	}
	switch {
	}
	switch {
	case 1 == x:
	case x == 2:
	}
	switch {
	case t.a == 1:
	case t.a == 2:
	}
	switch {
	case p.a == 1:
	case (p.a) == 2:
	}
	switch {
	case s[0] == 1:
	case s[0] == 2:
	}
	switch {
	case <-ch == 1:
	}
	switch {
	case x == <-ch:
	}
	switch {
	case fn == nil:
	case fn == nil:
	}
	switch {
	case func() {} == nil:
	}
	switch {
	case x == 1 /* c */, x == 2:
	case x ==
		3:
	}
L:
	switch {
	case x == 1:
		break L
	}
	switch x {
	case 1:
	}
	switch {
	case x == 1:
		switch {
		case y == 1:
		}
	}
	switch {
	case x == y:
	case x == T{}.a:
	}
	switch {
	case x == 1:
	case true:
	}
}

func generic[T comparable](a, b T) {
	switch {
	case a == b:
	}
}
