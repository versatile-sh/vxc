package maintidx

func Simple(a int) int {
	if a > 0 {
		return 1
	}
	return 0
}

func Tangled(a, b, c, d int) int {
	x := 0
	for i := 0; i < a; i++ {
		switch {
		case i > b && c > i:
			x += i * d
		case i < c || d > i:
			x -= i / (d + 1)
		default:
			for j := 0; j < i; j++ {
				if j%3 == 0 && a > j || b > j {
					x ^= j * i
				}
			}
		}
	}
	if x > 10 && d > 2 || c < 4 {
		x = x*a + b - c*d
	}
	return x
}
