package funlenset

func Short() int { // want "Function 'Short' has too many statements \\(3 > 1\\)"
	x := 0
	x++
	return x
}
