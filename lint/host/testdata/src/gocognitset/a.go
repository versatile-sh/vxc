package gocognitset

func Simple(a int) int { // want "cognitive complexity 2 of func `Simple` is high \\(> 1\\)"
	if a > 0 {
		return 1
	}
	if a < -1 {
		return 2
	}
	return 0
}

func Flat() {}
