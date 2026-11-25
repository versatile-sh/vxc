package m

func four() (int, int, int, int) { return 1, 2, 3, 4 }

func Always() {
	_, _, _, _ = four()
}
