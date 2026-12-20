package predeclareddeclare

func copy(a []int) int { return len(a) } // want `copy: same name as predeclared identifier` `copy: shadows predeclared identifier`

func F() int {
	len := 3 // want `len: same name as predeclared identifier` `len: shadows predeclared identifier`
	return len
}
