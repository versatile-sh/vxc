package alpha

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func F() {
	_, _, _ = four()
	_, _, _, _ = four()
}
