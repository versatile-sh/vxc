package gocognit

func Simple(a int) int {
	if a > 0 {
		return 1
	}
	return 0
}

func Nested(a, b int) int {
	x := 0
	for i := 0; i < a; i++ {
		if i > b {
			for j := 0; j < b; j++ {
				if j%2 == 0 && i > j {
					x++
				}
			}
		}
	}
	return x
}
