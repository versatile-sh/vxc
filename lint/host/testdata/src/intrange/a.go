package intrange

func A(n int) {
	for i := 0; i < 10; i++ { // want "for loop can be changed to use an integer range \\(Go 1.22\\+\\)"
		_ = i
	}
	for i := 0; i < n; i += 2 {
		_ = i
	}
}
