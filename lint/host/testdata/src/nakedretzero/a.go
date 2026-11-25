package nakedretzero

func Short() (n int) {
	n = 2
	return // want "naked return in func `Short` with 3 lines of code"
}
