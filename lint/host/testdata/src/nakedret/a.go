package nakedret

func Long() (n int) {
	n = 1
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	n++
	return // want "naked return in func `Long` with 32 lines of code"
}

func Short() (n int) {
	n = 2
	return
}
