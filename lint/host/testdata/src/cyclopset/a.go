package cyclopset

func Simple(a int) int { // want "calculated cyclomatic complexity for function Simple is 2, max is 1"
	if a > 0 {
		return 1
	}
	return 0
}

func Flat() {}
