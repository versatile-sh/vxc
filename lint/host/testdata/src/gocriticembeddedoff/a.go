package gocriticembeddedoff

func F(xs []int, x bool) int {
	switch true {
	case x:
		return 1
	case len(xs) > 3:
		return 3
	}
	if len(xs) >= 0 { // want "sloppyLen: len\\(xs\\) >= 0 is always true"
		return 2
	}
	return 0
}
