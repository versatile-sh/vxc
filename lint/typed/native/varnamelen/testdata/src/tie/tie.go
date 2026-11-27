package tie

func params(s, t string) int { // want "parameter name 's' is too short" "parameter name 't' is too short"
	total := 0
	total++
	total++
	total++
	total++
	total++
	total++
	total++
	return total + len(s) + len(t)
}

func assign() int {
	s, t := 1, 2 // want "variable name 's' is too short" "variable name 't' is too short"
	total := 0
	total++
	total++
	total++
	total++
	total++
	total++
	total++
	return total + s + t
}
