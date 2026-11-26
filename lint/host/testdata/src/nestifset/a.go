package nestifset

func Nested(a, b int) int {
	if a > 0 { // want "has complex nested blocks"
		if b > 0 {
			return 1
		}
	}
	return 0
}
