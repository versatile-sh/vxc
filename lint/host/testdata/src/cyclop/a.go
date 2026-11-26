package cyclop

func Simple(a int) int {
	if a > 0 {
		return 1
	}
	return 0
}

func Branchy(a, b, c int) int { // want "calculated cyclomatic complexity for function Branchy is 14, max is 10"
	x := 0
	if a > 0 && b > 0 {
		x++
	}
	if a > 1 || c > 1 {
		x++
	}
	for i := 0; i < a; i++ {
		if i%2 == 0 && c > i {
			x += i
		}
	}
	switch {
	case a > 5:
		x++
	case b > 5:
		x--
	case c > 5:
		x *= 2
	}
	if b > 2 && c > 2 || a > 2 {
		x++
	}
	return x
}
