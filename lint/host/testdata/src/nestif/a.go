package nestif

func Deep(a, b, c int) int {
	x := 0
	if a > 0 {
		if b > 0 {
			if c > 0 {
				x++
			} else {
				x--
			}
		}
	}
	return x
}

func Flat(a int) int {
	if a > 0 {
		return 1
	}
	return 0
}
