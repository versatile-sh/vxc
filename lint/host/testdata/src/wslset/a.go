package wslset

func F(a int) int {
	x := a
	if a > 0 {
		return x
	}
	return 0 // want "return statements should not be cuddled if block has more than two lines"
}
