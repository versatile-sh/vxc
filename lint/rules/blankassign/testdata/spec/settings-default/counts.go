package m

func two() (int, int)            { return 1, 2 }
func three() (int, int, int)     { return 1, 2, 3 }
func four() (int, int, int, int) { return 1, 2, 3, 4 }

func Counts() {
	a, b := two()
	_, _ = a, b
	_ = a
	_, _ = two()
	_, _, _ = three()
	_, _, _, _ = four()
}
